package device

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Tatonq/fitdock/internal/store"
)

const local = "../../testdata/local"

// runsOnly copies the three fixture runs and the truncated file into a temp dir.
func runsOnly(t *testing.T) string {
	t.Helper()
	names := []string{"2026-12-02-18-03-51.fit", "2026-11-29-05-13-45.fit", "2026-12-01-17-35-50.fit", "truncated.fit"}
	dir := t.TempDir()
	for _, n := range names {
		b, err := os.ReadFile(filepath.Join(local, n))
		if err != nil {
			t.Skip("fixtures not present")
		}
		if err := os.WriteFile(filepath.Join(dir, n), b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestImportFolderTwiceIsIdempotent(t *testing.T) {
	src := runsOnly(t)
	s, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	first, err := ImportFolder(s, src)
	if err != nil {
		t.Fatal(err)
	}
	// 3 good runs + truncated.fit which must fail without stopping the import.
	if first.New != 3 || first.Failed != 1 {
		t.Fatalf("first import = %+v", first)
	}
	second, err := ImportFolder(s, src)
	if err != nil {
		t.Fatal(err)
	}
	if second.New != 0 || second.Duplicate != 3 {
		t.Fatalf("second import = %+v", second)
	}
	if n, _ := s.CountActivities(); n != 3 {
		t.Fatalf("activities = %d, want 3", n)
	}
	files, _ := filepath.Glob(filepath.Join(s.Dir, "devices", "3528758183", "Activity", "*.fit"))
	if len(files) != 3 {
		t.Fatalf("library files = %d, want 3", len(files))
	}
}

func TestReopenKeepsData(t *testing.T) {
	src := runsOnly(t)
	dir := t.TempDir()
	s, err := store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ImportFolder(s, src); err != nil {
		t.Fatal(err)
	}
	s.Close()
	s, err = store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if n, _ := s.CountActivities(); n != 3 {
		t.Fatalf("after reopen = %d, want 3", n)
	}
}

// A copy of the watch's GARMIN folder: activities, workouts, schedule, totals.
func TestImportWatchFolder(t *testing.T) {
	src := filepath.Join(local, "watch")
	if _, err := os.Stat(filepath.Join(src, "GarminDevice.xml")); err != nil {
		t.Skip("watch fixture not present")
	}
	s, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	r, err := ImportFolder(s, src)
	if err != nil {
		t.Fatal(err)
	}
	if r.New != 2 || r.Failed != 0 || r.Other < 3 {
		t.Fatalf("result = %+v", r)
	}
	ds, _ := s.Devices()
	if len(ds) != 1 || ds[0].Serial != "3528758183" || ds[0].Model != "Forerunner 265" {
		t.Fatalf("devices = %+v", ds)
	}
	for _, p := range []string{"Schedule/Schedule.fit", "Totals/Totals.fit"} {
		if _, err := os.Stat(filepath.Join(s.DeviceDir("3528758183"), p)); err != nil {
			t.Errorf("missing %s", p)
		}
	}
	again, _ := ImportFolder(s, src)
	if again.New != 0 || again.Other != 0 {
		t.Fatalf("second import should change nothing: %+v", again)
	}
}

func TestReadDeviceXMLMissing(t *testing.T) {
	if _, ok := ReadDeviceXML(filepath.Join(t.TempDir(), "nope.xml")); ok {
		t.Fatal("missing file must return ok=false")
	}
}
