package device

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Tatonq/fitdock/internal/store"
)

// fakeWatch builds a GARMIN folder like the one GVFS shows.
func fakeWatch(t *testing.T) string {
	t.Helper()
	src := filepath.Join(local, "watch")
	if _, err := os.Stat(filepath.Join(src, "GarminDevice.xml")); err != nil {
		t.Skip("watch fixture not present")
	}
	root := filepath.Join(t.TempDir(), "mtp:host=091e_50a1_0000d25493a7", "Internal Storage", "GARMIN")
	err := filepath.Walk(src, func(p string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		dst := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(dst), 0o700); err != nil {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(dst, b, 0o400) // read-only, like a watch we must not touch
	})
	if err != nil {
		t.Fatal(err)
	}
	return root
}

func TestPullFolderTwice(t *testing.T) {
	root := fakeWatch(t)
	s, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	r, err := PullFolder(s, root, nil)
	if err != nil || r.New != 2 || r.Other < 3 || r.Failed != 0 {
		t.Fatalf("first = %+v, %v", r, err)
	}
	if r, _ = PullFolder(s, root, nil); r.New != 0 || r.Other != 0 {
		t.Fatalf("second = %+v", r)
	}
}

func TestNewFitFilesSkipsKnownActivities(t *testing.T) {
	got := newFitFiles("Activity", []string{"a.fit", "B.FIT", "c.txt"}, map[string]bool{"a.fit": true})
	if len(got) != 1 || got[0] != "B.FIT" {
		t.Fatalf("got %v", got)
	}
	if got := newFitFiles("Workouts", []string{"a.fit"}, map[string]bool{"a.fit": true}); len(got) != 1 {
		t.Fatalf("workouts must not be filtered by activity names: %v", got)
	}
}
