package device

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/Tatonq/fitdock/internal/store"
)

// Watch is a Garmin watch that is plugged in right now.
type Watch struct {
	ID     string `json:"id"`     // OS-specific handle (folder on Linux, PnP id on Windows)
	Serial string `json:"serial"` // from GarminDevice.xml, "" if unreadable
	Model  string `json:"model"`
	Label  string `json:"label"` // name to show
}

// ErrNoWatch is returned when no watch can be found.
var ErrNoWatch = errors.New("ไม่เจอนาฬิกา: ใช้สายที่มากับนาฬิกา (บางสายชาร์จได้อย่างเดียว), ปลดล็อกนาฬิกา และตั้ง USB Mode เป็น MTP")

// pullFolders are the GARMIN sub-folders fitdock copies. It only ever reads them.
var pullFolders = []string{"Activity", "Workouts", "Schedule", "Totals"}

// source reads files from a watch. Implementations must never write to it.
type source interface {
	// list returns file names in a GARMIN sub-folder ("" if the folder is missing).
	list(folder string) ([]string, error)
	// fetch copies one file into dstDir and returns the local path.
	fetch(folder, name, dstDir string) (string, error)
}

// pull copies new files from src into the library. Activities already in the
// library (same file name for this watch) are not read again.
func pull(s *store.Store, src source, w Watch, progress func(done, total int)) (Result, error) {
	if w.Serial != "" {
		if err := s.UpsertDevice(w.Serial, w.Model); err != nil {
			return Result{}, err
		}
	}
	have := map[string]bool{}
	if w.Serial != "" {
		names, _ := filepath.Glob(filepath.Join(s.DeviceDir(w.Serial), "Activity", "*"))
		for _, n := range names {
			have[strings.ToLower(filepath.Base(n))] = true
		}
	}
	type item struct{ folder, name string }
	var todo []item
	for _, folder := range pullFolders {
		names, err := src.list(folder)
		if err != nil {
			return Result{}, err
		}
		for _, n := range newFitFiles(folder, names, have) {
			todo = append(todo, item{folder, n})
		}
	}
	tmp, err := os.MkdirTemp("", "fitdock-pull-")
	if err != nil {
		return Result{}, err
	}
	defer os.RemoveAll(tmp)

	var paths []string
	var r Result
	for i, it := range todo {
		dst := filepath.Join(tmp, it.folder)
		if err := os.MkdirAll(dst, 0o700); err != nil {
			return r, err
		}
		p, err := src.fetch(it.folder, it.name, dst)
		if err != nil {
			r.Failed++
			r.Errors = append(r.Errors, it.name+": "+err.Error())
		} else {
			paths = append(paths, p)
		}
		if progress != nil {
			progress(i+1, len(todo))
		}
	}
	got := ImportFiles(s, paths, w.Serial)
	got.Failed += r.Failed
	got.Errors = append(r.Errors, got.Errors...)
	return got, nil
}

// newFitFiles keeps .fit names; in Activity it drops names already in the library.
func newFitFiles(folder string, names []string, have map[string]bool) []string {
	var out []string
	for _, n := range names {
		if !strings.EqualFold(filepath.Ext(n), ".fit") {
			continue
		}
		if folder == "Activity" && have[strings.ToLower(n)] {
			continue
		}
		out = append(out, n)
	}
	return out
}

// dirSource reads a mounted GARMIN folder (Linux GVFS, or any copied folder).
type dirSource struct{ root string }

func (d dirSource) list(folder string) ([]string, error) {
	ents, err := os.ReadDir(filepath.Join(d.root, folder))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range ents {
		if !e.IsDir() {
			out = append(out, e.Name())
		}
	}
	return out, nil
}

func (d dirSource) fetch(folder, name, dstDir string) (string, error) {
	b, err := os.ReadFile(filepath.Join(d.root, folder, name))
	if err != nil {
		return "", err
	}
	dst := filepath.Join(dstDir, name)
	return dst, os.WriteFile(dst, b, 0o600)
}

// PullFolder pulls from a GARMIN folder on disk, e.g. a watch mounted by the OS.
func PullFolder(s *store.Store, garminDir string, progress func(done, total int)) (Result, error) {
	w := Watch{ID: garminDir}
	if info, ok := ReadDeviceXML(filepath.Join(garminDir, "GarminDevice.xml")); ok {
		w.Serial, w.Model = info.Serial, info.Model
	}
	return pull(s, dirSource{root: garminDir}, w, progress)
}
