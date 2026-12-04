//go:build windows

package device

// Windows Portable Devices (WPD) reader. Reads a Garmin watch over MTP without
// extra drivers. Written against the WPD COM API from memory and NOT yet run
// on a real Windows machine: see docs/briefs/BRIEF-04-device-windows.md for the
// manual test list. Only read-only calls are used.

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"unsafe"

	"github.com/go-ole/go-ole"

	"github.com/Tatonq/fitdock/internal/store"
)

var (
	clsidPortableDeviceManager = ole.NewGUID("{0af10cec-2ecd-4b92-9581-34f6ae0637f3}")
	iidPortableDeviceManager   = ole.NewGUID("{a1567595-4c2f-4574-a6fa-ecef917b9a40}")
	clsidPortableDeviceFTM     = ole.NewGUID("{f7c0039a-4762-488a-b4b3-760ef9a1ba9b}")
	iidPortableDevice          = ole.NewGUID("{625e2df8-6392-4cf0-9ad1-3cfa5f17775c}")
	clsidPortableDeviceValues  = ole.NewGUID("{0c15d503-d017-47ce-9016-7b3f978721cc}")
	iidPortableDeviceValues    = ole.NewGUID("{6848f6f2-3155-4f86-b6f5-263eeeab3143}")

	// WPD_OBJECT_NAME / WPD_OBJECT_ORIGINAL_FILE_NAME share this GUID.
	wpdObjectGUID = ole.NewGUID("{ef6b490d-5cd8-437a-affc-da8b60ee4a3c}")
	// WPD_RESOURCE_DEFAULT
	wpdResourceGUID = ole.NewGUID("{e81e79be-34f0-41bf-b53f-f1a06ae87842}")
)

type propertyKey struct {
	fmtid ole.GUID
	pid   uint32
}

var (
	keyObjectName       = propertyKey{*wpdObjectGUID, 4}
	keyOriginalFileName = propertyKey{*wpdObjectGUID, 12}
	keyResourceDefault  = propertyKey{*wpdResourceGUID, 0}
	modOle32            = syscall.NewLazyDLL("ole32.dll")
	procCoTaskMemFree   = modOle32.NewProc("CoTaskMemFree")
)

const (
	stgmRead          = 0
	hrSFalse          = 1
	rpcEChangedMode   = 0x80010106
	eAccessDenied     = 0x80070005
	errWPDBusyMessage = "เปิดนาฬิกาไม่ได้ อาจมีโปรแกรมอื่นใช้อยู่ ให้ปิด Garmin Express แล้วลองใหม่"
)

// --- raw COM helpers --------------------------------------------------------

type comObj struct{ p unsafe.Pointer }

func (o comObj) call(method int, args ...uintptr) uintptr {
	vtbl := *(*unsafe.Pointer)(o.p)
	fn := *(*uintptr)(unsafe.Add(vtbl, method*int(unsafe.Sizeof(uintptr(0)))))
	r, _, _ := syscall.SyscallN(fn, append([]uintptr{uintptr(o.p)}, args...)...)
	return r
}

func (o comObj) release() {
	if o.p != nil {
		o.call(2)
	}
}

func hrErr(hr uintptr, what string) error {
	if int32(hr) >= 0 {
		return nil
	}
	if uint32(hr) == eAccessDenied {
		return errors.New(errWPDBusyMessage)
	}
	return fmt.Errorf("%s: HRESULT 0x%08x", what, uint32(hr))
}

func create(clsid, iid *ole.GUID) (comObj, error) {
	unk, err := ole.CreateInstance(clsid, iid)
	if err != nil {
		return comObj{}, err
	}
	return comObj{unsafe.Pointer(unk)}, nil
}

func wstr(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(s)
	return p
}

func takeWStr(p *uint16) string {
	if p == nil {
		return ""
	}
	s := ole.LpOleStrToString(p)
	procCoTaskMemFree.Call(uintptr(unsafe.Pointer(p)))
	return s
}

// withCOM runs f on a locked OS thread with COM initialised.
func withCOM(f func() error) error {
	errc := make(chan error, 1)
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		if err := ole.CoInitializeEx(0, ole.COINIT_MULTITHREADED); err != nil {
			var oe *ole.OleError
			if !errors.As(err, &oe) || (oe.Code() != hrSFalse && oe.Code() != rpcEChangedMode) {
				errc <- err
				return
			}
		} else {
			defer ole.CoUninitialize()
		}
		errc <- f()
	}()
	return <-errc
}

// --- device manager ----------------------------------------------------------

// IPortableDeviceManager vtable: 3 GetDevices, 5 GetDeviceFriendlyName, 7 GetDeviceManufacturer.
func deviceIDs(mgr comObj) ([]string, error) {
	var n uint32
	if err := hrErr(mgr.call(3, 0, uintptr(unsafe.Pointer(&n))), "GetDevices"); err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, nil
	}
	ptrs := make([]*uint16, n)
	if err := hrErr(mgr.call(3, uintptr(unsafe.Pointer(&ptrs[0])), uintptr(unsafe.Pointer(&n))), "GetDevices"); err != nil {
		return nil, err
	}
	ids := make([]string, 0, n)
	for _, p := range ptrs[:n] {
		ids = append(ids, takeWStr(p))
	}
	return ids, nil
}

func deviceString(mgr comObj, method int, id string) string {
	var n uint32
	mgr.call(method, uintptr(unsafe.Pointer(wstr(id))), 0, uintptr(unsafe.Pointer(&n)))
	if n == 0 {
		return ""
	}
	buf := make([]uint16, n)
	if hrErr(mgr.call(method, uintptr(unsafe.Pointer(wstr(id))), uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&n))), "device string") != nil {
		return ""
	}
	return syscall.UTF16ToString(buf)
}

// --- opened device -------------------------------------------------------------

type wpdDevice struct {
	dev, content, props, res comObj
	garmin                   string            // object id of the GARMIN folder
	folders                  map[string]string // sub-folder name -> object id
}

func openDevice(pnpID string) (*wpdDevice, error) {
	dev, err := create(clsidPortableDeviceFTM, iidPortableDevice)
	if err != nil {
		return nil, err
	}
	client, err := create(clsidPortableDeviceValues, iidPortableDeviceValues)
	if err != nil {
		dev.release()
		return nil, err
	}
	defer client.release()
	// IPortableDevice vtable: 3 Open, 5 Content, 8 Close.
	if err := hrErr(dev.call(3, uintptr(unsafe.Pointer(wstr(pnpID))), uintptr(client.p)), "Open"); err != nil {
		dev.release()
		return nil, err
	}
	d := &wpdDevice{dev: dev, folders: map[string]string{}}
	var content unsafe.Pointer
	if err := hrErr(dev.call(5, uintptr(unsafe.Pointer(&content))), "Content"); err != nil {
		d.close()
		return nil, err
	}
	d.content = comObj{content}
	// IPortableDeviceContent vtable: 3 EnumObjects, 4 Properties, 5 Transfer.
	var props, res unsafe.Pointer
	if err := hrErr(d.content.call(4, uintptr(unsafe.Pointer(&props))), "Properties"); err != nil {
		d.close()
		return nil, err
	}
	d.props = comObj{props}
	if err := hrErr(d.content.call(5, uintptr(unsafe.Pointer(&res))), "Transfer"); err != nil {
		d.close()
		return nil, err
	}
	d.res = comObj{res}
	if err := d.findGarmin(); err != nil {
		d.close()
		return nil, err
	}
	return d, nil
}

func (d *wpdDevice) close() {
	d.res.release()
	d.props.release()
	d.content.release()
	if d.dev.p != nil {
		d.dev.call(8) // Close
	}
	d.dev.release()
}

// children lists child object ids. IEnumPortableDeviceObjectIDs: 3 Next.
func (d *wpdDevice) children(parent string) ([]string, error) {
	var enum unsafe.Pointer
	if err := hrErr(d.content.call(3, 0, uintptr(unsafe.Pointer(wstr(parent))), 0, uintptr(unsafe.Pointer(&enum))), "EnumObjects"); err != nil {
		return nil, err
	}
	e := comObj{enum}
	defer e.release()
	var out []string
	for {
		ids := make([]*uint16, 32)
		var got uint32
		hr := e.call(3, uintptr(len(ids)), uintptr(unsafe.Pointer(&ids[0])), uintptr(unsafe.Pointer(&got)))
		for _, p := range ids[:got] {
			out = append(out, takeWStr(p))
		}
		if hr != 0 || got == 0 { // S_FALSE or error: done
			if int32(hr) < 0 {
				return out, hrErr(hr, "Next")
			}
			return out, nil
		}
	}
}

// name reads WPD_OBJECT_ORIGINAL_FILE_NAME, falling back to WPD_OBJECT_NAME.
// IPortableDeviceProperties: 5 GetValues. IPortableDeviceValues: 8 GetStringValue.
func (d *wpdDevice) name(id string) string {
	var vals unsafe.Pointer
	if hrErr(d.props.call(5, uintptr(unsafe.Pointer(wstr(id))), 0, uintptr(unsafe.Pointer(&vals))), "GetValues") != nil {
		return ""
	}
	v := comObj{vals}
	defer v.release()
	for _, k := range []propertyKey{keyOriginalFileName, keyObjectName} {
		var s *uint16
		if int32(v.call(8, uintptr(unsafe.Pointer(&k)), uintptr(unsafe.Pointer(&s)))) >= 0 && s != nil {
			return takeWStr(s)
		}
	}
	return ""
}

func (d *wpdDevice) childByName(parent, want string) (string, bool) {
	ids, err := d.children(parent)
	if err != nil {
		return "", false
	}
	for _, id := range ids {
		if strings.EqualFold(d.name(id), want) {
			return id, true
		}
	}
	return "", false
}

// findGarmin walks DEVICE -> storage -> GARMIN and indexes its sub-folders.
func (d *wpdDevice) findGarmin() error {
	storages, err := d.children("DEVICE")
	if err != nil {
		return err
	}
	for _, st := range storages {
		if g, ok := d.childByName(st, "GARMIN"); ok {
			d.garmin = g
			kids, err := d.children(g)
			if err != nil {
				return err
			}
			for _, k := range kids {
				d.folders[strings.ToLower(d.name(k))] = k
			}
			return nil
		}
	}
	return errors.New("เปิดนาฬิกาได้แต่ไม่เจอโฟลเดอร์ GARMIN")
}

// read copies one object into w. IPortableDeviceResources: 5 GetStream. IStream: 3 Read.
func (d *wpdDevice) read(id string, w io.Writer) error {
	var optimal uint32
	var stream unsafe.Pointer
	if err := hrErr(d.res.call(5, uintptr(unsafe.Pointer(wstr(id))), uintptr(unsafe.Pointer(&keyResourceDefault)),
		stgmRead, uintptr(unsafe.Pointer(&optimal)), uintptr(unsafe.Pointer(&stream))), "GetStream"); err != nil {
		return err
	}
	s := comObj{stream}
	defer s.release()
	if optimal == 0 || optimal > 1<<20 {
		optimal = 64 << 10
	}
	buf := make([]byte, optimal)
	for {
		var n uint32
		hr := s.call(3, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), uintptr(unsafe.Pointer(&n)))
		if n > 0 {
			if _, err := w.Write(buf[:n]); err != nil {
				return err
			}
		}
		if int32(hr) < 0 {
			return hrErr(hr, "Read")
		}
		if n == 0 || hr == hrSFalse {
			return nil
		}
	}
}

// wpdSource adapts an open device to the shared pull logic.
type wpdSource struct{ d *wpdDevice }

func (s wpdSource) list(folder string) ([]string, error) {
	id, ok := s.d.folders[strings.ToLower(folder)]
	if !ok {
		return nil, nil
	}
	ids, err := s.d.children(id)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, c := range ids {
		if n := s.d.name(c); n != "" {
			names = append(names, n)
		}
	}
	return names, nil
}

func (s wpdSource) fetch(folder, name, dstDir string) (string, error) {
	parent, ok := s.d.folders[strings.ToLower(folder)]
	if !ok {
		return "", fmt.Errorf("no folder %s", folder)
	}
	id, ok := s.d.childByName(parent, name)
	if !ok {
		return "", fmt.Errorf("no file %s", name)
	}
	dst := filepath.Join(dstDir, name)
	f, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600) // local temp file, not the watch
	if err != nil {
		return "", err
	}
	defer f.Close()
	return dst, s.d.read(id, f)
}

func (s wpdSource) deviceXML() (Info, bool) {
	id, ok := s.d.childByName(s.d.garmin, "GarminDevice.xml")
	if !ok {
		return Info{}, false
	}
	tmp, err := os.CreateTemp("", "fitdock-*.xml")
	if err != nil {
		return Info{}, false
	}
	defer os.Remove(tmp.Name())
	err = s.d.read(id, tmp)
	tmp.Close()
	if err != nil {
		return Info{}, false
	}
	return ReadDeviceXML(tmp.Name())
}

// --- public API -----------------------------------------------------------

// ListWatches finds Garmin devices known to Windows Portable Devices.
func ListWatches() ([]Watch, error) {
	var out []Watch
	err := withCOM(func() error {
		mgr, err := create(clsidPortableDeviceManager, iidPortableDeviceManager)
		if err != nil {
			return err
		}
		defer mgr.release()
		ids, err := deviceIDs(mgr)
		if err != nil {
			return err
		}
		for _, id := range ids {
			maker := deviceString(mgr, 7, id)
			label := deviceString(mgr, 5, id)
			if !isGarmin(maker, label) {
				continue
			}
			w := Watch{ID: id, Label: label}
			if d, err := openDevice(id); err == nil {
				if info, ok := (wpdSource{d}).deviceXML(); ok {
					w.Serial, w.Model = info.Serial, info.Model
				}
				d.close()
			}
			out = append(out, w)
		}
		return nil
	})
	return out, err
}

// Pull copies new files from the watch into the library.
func Pull(s *store.Store, w Watch, progress func(done, total int)) (Result, error) {
	var r Result
	err := withCOM(func() error {
		d, err := openDevice(w.ID)
		if err != nil {
			return err
		}
		defer d.close()
		src := wpdSource{d}
		if w.Serial == "" {
			if info, ok := src.deviceXML(); ok {
				w.Serial, w.Model = info.Serial, info.Model
			}
		}
		r, err = pull(s, src, w, progress)
		return err
	})
	return r, err
}
