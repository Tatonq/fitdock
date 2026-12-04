package device

import (
	"path/filepath"
	"testing"

	"github.com/Tatonq/fitdock/internal/store"
)

func TestListWatchesFindsGVFSMount(t *testing.T) {
	root := fakeWatch(t)
	old := gvfsRoot
	gvfsRoot = func() string { return filepath.Dir(filepath.Dir(filepath.Dir(root))) }
	defer func() { gvfsRoot = old }()

	ws, err := ListWatches()
	if err != nil || len(ws) != 1 {
		t.Fatalf("watches = %+v, err %v", ws, err)
	}
	if ws[0].Serial != "3528758183" || ws[0].Model != "Forerunner 265" || ws[0].ID != root {
		t.Fatalf("watch = %+v", ws[0])
	}
}

func TestListWatchesNone(t *testing.T) {
	old := gvfsRoot
	gvfsRoot = func() string { return t.TempDir() }
	defer func() { gvfsRoot = old }()
	if ws, err := ListWatches(); err != nil || len(ws) != 0 {
		t.Fatalf("want none, got %+v %v", ws, err)
	}
}

func TestPullTwice(t *testing.T) {
	root := fakeWatch(t)
	s, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	w := Watch{ID: root, Serial: "3528758183", Model: "Forerunner 265"}
	var calls int
	r, err := Pull(s, w, func(done, total int) { calls++ })
	if err != nil {
		t.Fatal(err)
	}
	if r.New != 2 || r.Failed != 0 || r.Other < 3 || calls == 0 {
		t.Fatalf("first pull = %+v (progress calls %d)", r, calls)
	}
	r, err = Pull(s, w, nil)
	if err != nil {
		t.Fatal(err)
	}
	if r.New != 0 || r.Other != 0 {
		t.Fatalf("second pull must add nothing: %+v", r)
	}
}

func TestPullMissingWatch(t *testing.T) {
	s, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if _, err := Pull(s, Watch{ID: filepath.Join(t.TempDir(), "gone")}, nil); err != ErrNoWatch {
		t.Fatalf("err = %v, want ErrNoWatch", err)
	}
}
