// Package device brings .fit files into the library: from a folder here, and
// from a plugged-in watch in the OS-specific files.
package device

import (
	"encoding/xml"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/Tatonq/fitdock/internal/fitx"
	"github.com/Tatonq/fitdock/internal/store"
)

// Result counts the outcome of an import.
type Result struct {
	New       int      `json:"new"`       // new runs
	Duplicate int      `json:"duplicate"` // runs already in the library
	Other     int      `json:"other"`     // workout / schedule / totals files updated
	Failed    int      `json:"failed"`
	Errors    []string `json:"errors"` // file name + reason, never file contents
}

// Info describes a watch, read from GARMIN/GarminDevice.xml.
type Info struct {
	Serial string `json:"serial"`
	Model  string `json:"model"`
}

// ReadDeviceXML parses GarminDevice.xml. It returns ok=false if the file is
// missing or has no serial.
func ReadDeviceXML(path string) (Info, bool) {
	b, err := os.ReadFile(path)
	if err != nil {
		return Info{}, false
	}
	var doc struct {
		ID    string `xml:"Id"`
		Model struct {
			Description string `xml:"Description"`
		} `xml:"Model"`
	}
	if xml.Unmarshal(b, &doc) != nil || strings.TrimSpace(doc.ID) == "" {
		return Info{}, false
	}
	return Info{Serial: strings.TrimSpace(doc.ID), Model: strings.TrimSpace(doc.Model.Description)}, true
}

// ImportFolder imports every .fit file under dir (including sub-folders such
// as Activity/ and Workouts/). It never writes to dir.
func ImportFolder(s *store.Store, dir string) (Result, error) {
	var paths []string
	info, hasInfo := Info{}, false
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		switch {
		case strings.EqualFold(filepath.Ext(p), ".fit"):
			paths = append(paths, p)
		case strings.EqualFold(d.Name(), "GarminDevice.xml") && !hasInfo:
			info, hasInfo = ReadDeviceXML(p)
		}
		return nil
	})
	if err != nil {
		return Result{}, err
	}
	if hasInfo {
		if err := s.UpsertDevice(info.Serial, info.Model); err != nil {
			return Result{}, err
		}
	}
	return ImportFiles(s, paths, info.Serial), nil
}

// ImportFiles imports the given files (e.g. dropped onto the window).
// Activities go first so their serial can own workout/schedule/totals files
// when serial is empty.
func ImportFiles(s *store.Store, paths []string, serial string) Result {
	sort.SliceStable(paths, func(i, j int) bool { return isActivityPath(paths[i]) && !isActivityPath(paths[j]) })
	var r Result
	for _, p := range paths {
		st, kind, err := s.ImportFile(p, serial)
		switch {
		case st == store.Failed:
			r.Failed++
			msg := filepath.Base(p)
			if err != nil {
				msg += ": " + err.Error()
			}
			r.Errors = append(r.Errors, msg)
		case kind != fitx.KindActivity:
			if st == store.Imported {
				r.Other++
			}
		case st == store.Imported:
			r.New++
			if serial == "" {
				serial = lastSerial(s)
			}
		default:
			r.Duplicate++
		}
	}
	return r
}

func isActivityPath(p string) bool {
	dir := strings.ToLower(filepath.Base(filepath.Dir(p)))
	return dir != "workouts" && dir != "schedule" && dir != "totals"
}

// lastSerial picks the device of the most recent import, used to own side files.
func lastSerial(s *store.Store) string {
	ds, err := s.Devices()
	if err != nil || len(ds) == 0 {
		return ""
	}
	return ds[0].Serial
}
