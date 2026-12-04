// Package device brings .fit files into the library: from a folder here, and
// from a plugged-in watch in the OS-specific files (BRIEF-03, BRIEF-04).
package device

import (
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/Tatonq/fitdock/internal/store"
)

// Result counts the outcome of an import.
type Result struct {
	New       int      `json:"new"`
	Duplicate int      `json:"duplicate"`
	Failed    int      `json:"failed"`
	Errors    []string `json:"errors"` // file name + reason, no file contents
}

// ImportFolder imports every .fit file under dir (including sub-folders such
// as Activity/). It never writes to dir.
func ImportFolder(s *store.Store, dir string) (Result, error) {
	var paths []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && strings.EqualFold(filepath.Ext(p), ".fit") {
			paths = append(paths, p)
		}
		return nil
	})
	if err != nil {
		return Result{}, err
	}
	return ImportFiles(s, paths), nil
}

// ImportFiles imports the given files (e.g. dropped onto the window).
func ImportFiles(s *store.Store, paths []string) Result {
	var r Result
	for _, p := range paths {
		st, err := s.ImportFile(p)
		switch st {
		case store.Imported:
			r.New++
		case store.Duplicate:
			r.Duplicate++
		default:
			r.Failed++
			msg := filepath.Base(p)
			if err != nil {
				msg += ": " + err.Error()
			}
			r.Errors = append(r.Errors, msg)
		}
	}
	return r
}
