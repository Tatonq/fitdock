package device

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Tatonq/fitdock/internal/store"
)

func fixtures(t *testing.T) string {
	t.Helper()
	dir := filepath.Join("..", "..", "testdata", "local")
	if _, err := os.Stat(filepath.Join(dir, "2026-12-02-18-03-51.fit")); err != nil {
		t.Skip("fixtures not present")
	}
	return dir
}

func TestImportFolderTwiceIsIdempotent(t *testing.T) {
	src := fixtures(t)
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
	src := fixtures(t)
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
