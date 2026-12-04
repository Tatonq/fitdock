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

// A run without warnings must come back with an empty list, not null (the UI reads .length).
func TestFlagsNeverNull(t *testing.T) {
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if _, err := s.db.Exec(`INSERT INTO devices(serial) VALUES('1');
		INSERT INTO activities(device_serial,file_name,sha256,start_time,sport,distance_m,elapsed_s,moving_s,flags)
		VALUES('1','a.fit','x','2026-12-01T10:00:00Z','running',1,1,1,'null')`); err != nil {
		t.Fatal(err)
	}
	rows, err := s.ListActivities(Filter{})
	if err != nil || len(rows) != 1 || rows[0].Flags == nil {
		t.Fatalf("rows = %+v, err %v", rows, err)
	}
}

func TestThemeSetting(t *testing.T) {
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	st, err := s.GetSettings()
	if err != nil || st.Theme != "system" {
		t.Fatalf("default theme = %q, %v; want system", st.Theme, err)
	}
	st.Theme = "dark"
	if err := s.SaveSettings(st); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.GetSettings(); got.Theme != "dark" {
		t.Fatalf("theme after save = %q; want dark", got.Theme)
	}
	st.Theme = "blue"
	if err := s.SaveSettings(st); err == nil {
		t.Fatal("saved an unknown theme")
	}
}
