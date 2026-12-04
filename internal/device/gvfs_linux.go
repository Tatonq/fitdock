package device

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Tatonq/fitdock/internal/store"
)

// gvfsRoot is where GNOME mounts MTP devices. Overridable in tests.
var gvfsRoot = func() string { return fmt.Sprintf("/run/user/%d/gvfs", os.Getuid()) }

// ListWatches finds Garmin watches mounted by GVFS (USB vendor 091e).
func ListWatches() ([]Watch, error) {
	hosts, err := filepath.Glob(filepath.Join(gvfsRoot(), "mtp:host=091e_*"))
	if err != nil {
		return nil, err
	}
	var out []Watch
	for _, h := range hosts {
		dirs, _ := filepath.Glob(filepath.Join(h, "*", "GARMIN"))
		if len(dirs) == 0 {
			continue
		}
		w := Watch{ID: dirs[0], Label: strings.TrimPrefix(filepath.Base(h), "mtp:host=")}
		if info, ok := ReadDeviceXML(filepath.Join(dirs[0], "GarminDevice.xml")); ok {
			w.Serial, w.Model = info.Serial, info.Model
			w.Label = info.Model
		}
		out = append(out, w)
	}
	return out, nil
}

// Pull copies new files from a watch found by ListWatches.
func Pull(s *store.Store, w Watch, progress func(done, total int)) (Result, error) {
	if _, err := os.Stat(w.ID); err != nil {
		return Result{}, ErrNoWatch
	}
	return pull(s, dirSource{root: w.ID}, w, progress)
}
