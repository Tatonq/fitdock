package store

import (
	"testing"
)

func TestMigrateIsRepeatable(t *testing.T) {
	dir := t.TempDir()
	for i := 0; i < 2; i++ {
		s, err := Open(dir)
		if err != nil {
			t.Fatalf("open %d: %v", i, err)
		}
		if n, err := s.CountActivities(); err != nil || n != 0 {
			t.Fatalf("count = %d, %v", n, err)
		}
		s.Close()
	}
}

func TestRefusesNewerSchema(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(`UPDATE meta SET value='999' WHERE key='schema_version'`); err != nil {
		t.Fatal(err)
	}
	s.Close()
	if _, err := Open(dir); err == nil {
		t.Fatal("expected error for newer schema")
	}
}

func TestDataDirOverride(t *testing.T) {
	t.Setenv("FITDOCK_DATA_DIR", "/tmp/x-fitdock")
	if d, _ := DefaultDir(); d != "/tmp/x-fitdock" {
		t.Fatalf("DefaultDir = %s", d)
	}
}
