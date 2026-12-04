// Package store keeps fitdock's library: original .fit files under
// devices/<serial>/Activity/ and an SQLite index (docs/spec.md section 6).
package store

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"

	_ "modernc.org/sqlite" // pure-Go SQLite driver (no cgo)

	"github.com/Tatonq/fitdock/internal/analysis"
	"github.com/Tatonq/fitdock/internal/config"
	"github.com/Tatonq/fitdock/internal/fitx"
)

// DBName is the index file inside the data dir.
const DBName = "fitdock.db"

// DefaultDir is %APPDATA%\fitdock on Windows and ~/.local/share/fitdock elsewhere.
// FITDOCK_DATA_DIR overrides both.
func DefaultDir() (string, error) {
	if d := os.Getenv("FITDOCK_DATA_DIR"); d != "" {
		return d, nil
	}
	if runtime.GOOS == "windows" {
		d, err := os.UserConfigDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(d, "fitdock"), nil
	}
	if d := os.Getenv("XDG_DATA_HOME"); d != "" {
		return filepath.Join(d, "fitdock"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "share", "fitdock"), nil
}

// Store is an open library.
type Store struct {
	Dir   string
	db    *sql.DB
	rules config.Rules
}

// Open creates the data dir if needed and migrates the database.
func Open(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", filepath.Join(dir, DBName)+"?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	s := &Store{Dir: dir, db: db, rules: config.Default()}
	if err := s.migrate(); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

// Close closes the database.
func (s *Store) Close() error { return s.db.Close() }

// migrations run in order; never edit an existing entry, only append.
var migrations = []string{
	`CREATE TABLE devices (
		serial TEXT PRIMARY KEY, model TEXT NOT NULL DEFAULT '', name TEXT NOT NULL DEFAULT '',
		first_seen TEXT NOT NULL DEFAULT (datetime('now')), last_import TEXT);
	CREATE TABLE activities (
		id INTEGER PRIMARY KEY, device_serial TEXT NOT NULL REFERENCES devices(serial),
		file_name TEXT NOT NULL, sha256 TEXT NOT NULL UNIQUE, start_time TEXT NOT NULL, sport TEXT NOT NULL,
		distance_m REAL NOT NULL, elapsed_s REAL NOT NULL, moving_s REAL NOT NULL,
		avg_hr INTEGER, max_hr INTEGER, avg_power INTEGER, avg_cadence INTEGER,
		te_aerobic REAL, te_anaerobic REAL, workout_name TEXT NOT NULL DEFAULT '', flags TEXT NOT NULL DEFAULT '[]');
	CREATE INDEX activities_start ON activities(device_serial, start_time);
	CREATE TABLE laps (
		activity_id INTEGER NOT NULL REFERENCES activities(id) ON DELETE CASCADE, idx INTEGER NOT NULL,
		intensity TEXT NOT NULL, workout_step_idx INTEGER, distance_m REAL NOT NULL, elapsed_s REAL NOT NULL,
		moving_s REAL NOT NULL, avg_hr INTEGER, max_hr INTEGER, avg_cadence INTEGER, avg_power INTEGER,
		PRIMARY KEY (activity_id, idx));
	CREATE TABLE workout_steps (
		activity_id INTEGER NOT NULL REFERENCES activities(id) ON DELETE CASCADE, idx INTEGER NOT NULL,
		intensity TEXT NOT NULL, duration_type TEXT NOT NULL, duration_value REAL NOT NULL,
		target_type TEXT NOT NULL, target_low INTEGER, target_high INTEGER, notes TEXT NOT NULL DEFAULT '',
		PRIMARY KEY (activity_id, idx));
	CREATE TABLE efforts (
		activity_id INTEGER NOT NULL REFERENCES activities(id) ON DELETE CASCADE,
		distance_m REAL NOT NULL, time_s REAL NOT NULL, PRIMARY KEY (activity_id, distance_m));
	CREATE TABLE feel (
		activity_id INTEGER PRIMARY KEY REFERENCES activities(id) ON DELETE CASCADE,
		rpe INTEGER, feel INTEGER, note TEXT NOT NULL DEFAULT '');
	CREATE TABLE notes (
		id INTEGER PRIMARY KEY, device_serial TEXT NOT NULL, date TEXT NOT NULL,
		category TEXT NOT NULL DEFAULT '', text TEXT NOT NULL DEFAULT '');`,
}

func (s *Store) migrate() error {
	if _, err := s.db.Exec(`CREATE TABLE IF NOT EXISTS meta (key TEXT PRIMARY KEY, value TEXT NOT NULL)`); err != nil {
		return err
	}
	var cur int
	var v string
	err := s.db.QueryRow(`SELECT value FROM meta WHERE key='schema_version'`).Scan(&v)
	switch {
	case errors.Is(err, sql.ErrNoRows):
	case err != nil:
		return err
	default:
		if cur, err = strconv.Atoi(v); err != nil {
			return fmt.Errorf("bad schema_version %q", v)
		}
	}
	if cur > len(migrations) {
		return fmt.Errorf("database schema %d is newer than this fitdock (%d); refusing to write", cur, len(migrations))
	}
	for i := cur; i < len(migrations); i++ {
		tx, err := s.db.Begin()
		if err != nil {
			return err
		}
		if _, err := tx.Exec(migrations[i]); err != nil {
			tx.Rollback()
			return fmt.Errorf("migration %d: %w", i+1, err)
		}
		if _, err := tx.Exec(`INSERT INTO meta(key,value) VALUES('schema_version',?)
			ON CONFLICT(key) DO UPDATE SET value=excluded.value`, strconv.Itoa(i+1)); err != nil {
			tx.Rollback()
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	return nil
}

// ImportStatus is the outcome for one file.
type ImportStatus int

const (
	Imported ImportStatus = iota
	Duplicate
	Failed
)

// UnknownDevice is used for workout/schedule/totals files when the watch that
// owns them is not known.
const UnknownDevice = "unknown"

// ImportFile copies one .fit file into the library. Activities are indexed and
// de-duplicated by sha256. Workout, Schedule and Totals files are stored under
// deviceSerial (they carry no device serial of their own); the latest copy wins.
// It returns the file kind (fitx.Kind*) with the status.
func (s *Store) ImportFile(path, deviceSerial string) (ImportStatus, string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Failed, "", err
	}
	sum := sha256.Sum256(data)
	hash := hex.EncodeToString(sum[:])
	var exists int
	if err := s.db.QueryRow(`SELECT count(*) FROM activities WHERE sha256=?`, hash).Scan(&exists); err != nil {
		return Failed, "", err
	}
	if exists > 0 {
		return Duplicate, fitx.KindActivity, nil
	}
	file, err := fitx.DecodeAny(bytes.NewReader(data))
	if err != nil {
		return Failed, "", err
	}
	if file.Kind != fitx.KindActivity {
		st, err := s.storeSideFile(file.Kind, deviceSerial, filepath.Base(path), data)
		return st, file.Kind, err
	}
	st, err := s.importActivity(path, hash, data, file.Activity)
	return st, fitx.KindActivity, err
}

// storeSideFile keeps workout, schedule and totals files next to the activities.
func (s *Store) storeSideFile(kind, serial, name string, data []byte) (ImportStatus, error) {
	if serial == "" {
		serial = UnknownDevice
	}
	var dst string
	switch kind {
	case fitx.KindWorkout:
		dst = filepath.Join(s.Dir, "devices", serial, "Workouts", name)
	case fitx.KindSchedule:
		dst = filepath.Join(s.Dir, "devices", serial, "Schedule", "Schedule.fit")
	case fitx.KindTotals:
		dst = filepath.Join(s.Dir, "devices", serial, "Totals", "Totals.fit")
	default:
		return Failed, fmt.Errorf("%s: not an activity, workout, schedule or totals file", name)
	}
	if old, err := os.ReadFile(dst); err == nil && bytes.Equal(old, data) {
		return Duplicate, nil
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o700); err != nil {
		return Failed, err
	}
	if serial != UnknownDevice {
		if err := s.UpsertDevice(serial, ""); err != nil {
			return Failed, err
		}
	}
	return Imported, os.WriteFile(dst, data, 0o600)
}

func (s *Store) importActivity(path, hash string, data []byte, act *fitx.Activity) (ImportStatus, error) {
	res := analysis.Analyze(act, s.rules)
	serial := strconv.FormatUint(uint64(act.Serial), 10)

	dst, err := s.copyIn(serial, filepath.Base(path), hash, data)
	if err != nil {
		return Failed, err
	}
	if err := s.index(serial, filepath.Base(dst), hash, act, res); err != nil {
		os.Remove(dst)
		return Failed, err
	}
	return Imported, nil
}

// copyIn writes data to devices/<serial>/Activity/<name>, never overwriting a
// different file with the same name.
func (s *Store) copyIn(serial, name, hash string, data []byte) (string, error) {
	dir := filepath.Join(s.Dir, "devices", serial, "Activity")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	dst := filepath.Join(dir, name)
	if _, err := os.Stat(dst); err == nil {
		dst = filepath.Join(dir, hash[:12]+"-"+name)
	}
	return dst, os.WriteFile(dst, data, 0o600)
}

func (s *Store) index(serial, file, hash string, a *fitx.Activity, res analysis.Result) error {
	if res.Flags == nil {
		res.Flags = []analysis.Flag{}
	}
	flags, err := json.Marshal(res.Flags)
	if err != nil {
		return err
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`INSERT INTO devices(serial) VALUES(?)
		ON CONFLICT(serial) DO UPDATE SET last_import=datetime('now')`, serial); err != nil {
		return err
	}
	r, err := tx.Exec(`INSERT INTO activities(device_serial,file_name,sha256,start_time,sport,distance_m,elapsed_s,moving_s,
		avg_hr,max_hr,avg_power,avg_cadence,te_aerobic,te_anaerobic,workout_name,flags)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		serial, file, hash, a.Start.UTC().Format("2006-01-02T15:04:05Z"), a.Sport, a.DistanceM, a.ElapsedS, res.MovingS,
		nullInt(a.AvgHR), nullInt(a.MaxHR), nullInt(a.AvgPower), nullInt(a.AvgCadence),
		nullFloat(a.TEAerobic), nullFloat(a.TEAnaerobic), a.WorkoutName, string(flags))
	if err != nil {
		return err
	}
	id, err := r.LastInsertId()
	if err != nil {
		return err
	}
	for _, l := range a.Laps {
		var step any
		if l.StepIndex >= 0 {
			step = l.StepIndex
		}
		if _, err := tx.Exec(`INSERT INTO laps VALUES(?,?,?,?,?,?,?,?,?,?,?)`, id, l.Index, l.Intensity, step,
			l.DistanceM, l.ElapsedS, l.TimerS, nullInt(l.AvgHR), nullInt(l.MaxHR), nullInt(l.AvgCadence), nullInt(l.AvgPower)); err != nil {
			return err
		}
	}
	for _, st := range a.Steps {
		target := "open"
		if st.TargetHR {
			target = "heart_rate"
		}
		if _, err := tx.Exec(`INSERT INTO workout_steps VALUES(?,?,?,?,?,?,?,?,?)`, id, st.Index, st.Intensity, st.DurationType,
			st.DurationValue, target, nullInt(st.TargetLow), nullInt(st.TargetHigh), st.Name); err != nil {
			return err
		}
	}
	for _, e := range res.Efforts {
		if _, err := tx.Exec(`INSERT INTO efforts VALUES(?,?,?)`, id, e.DistanceM, e.TimeS); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// CountActivities returns how many activities the library holds.
func (s *Store) CountActivities() (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT count(*) FROM activities`).Scan(&n)
	return n, err
}

func nullInt(v int) any {
	if v == 0 {
		return nil
	}
	return v
}

func nullFloat(v float64) any {
	if v == 0 {
		return nil
	}
	return v
}
