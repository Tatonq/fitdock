package store

import (
	"archive/zip"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Tatonq/fitdock/internal/analysis"
)

// Device is one watch in the library.
type Device struct {
	Serial     string `json:"serial"`
	Model      string `json:"model"`
	Name       string `json:"name"`
	FirstSeen  string `json:"firstSeen"`
	LastImport string `json:"lastImport"`
	Runs       int    `json:"runs"`
}

// UpsertDevice records a watch; a non-empty model updates the stored one.
func (s *Store) UpsertDevice(serial, model string) error {
	_, err := s.db.Exec(`INSERT INTO devices(serial, model, last_import) VALUES(?, ?, datetime('now'))
		ON CONFLICT(serial) DO UPDATE SET last_import=datetime('now'),
		model=CASE WHEN excluded.model<>'' THEN excluded.model ELSE devices.model END`, serial, model)
	return err
}

// Devices lists the watches in the library, newest import first.
func (s *Store) Devices() ([]Device, error) {
	rows, err := s.db.Query(`SELECT d.serial, d.model, d.name, d.first_seen, coalesce(d.last_import,''),
		(SELECT count(*) FROM activities a WHERE a.device_serial=d.serial)
		FROM devices d ORDER BY coalesce(d.last_import, d.first_seen) DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Device
	for rows.Next() {
		var d Device
		if err := rows.Scan(&d.Serial, &d.Model, &d.Name, &d.FirstSeen, &d.LastImport, &d.Runs); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// ActivityRow is the indexed summary of one run.
type ActivityRow struct {
	ID           int64           `json:"id"`
	DeviceSerial string          `json:"deviceSerial"`
	FileName     string          `json:"fileName"`
	Start        time.Time       `json:"start"`
	Sport        string          `json:"sport"`
	DistanceM    float64         `json:"distanceM"`
	ElapsedS     float64         `json:"elapsedS"`
	MovingS      float64         `json:"movingS"`
	AvgHR        int             `json:"avgHR"`
	MaxHR        int             `json:"maxHR"`
	AvgPower     int             `json:"avgPower"`
	AvgCadence   int             `json:"avgCadence"`
	TEAerobic    float64         `json:"teAerobic"`
	TEAnaerobic  float64         `json:"teAnaerobic"`
	WorkoutName  string          `json:"workoutName"`
	Flags        []analysis.Flag `json:"flags"`
	RPE          int             `json:"rpe"`
}

// Filter narrows ListActivities. Empty fields match everything. From and To
// are inclusive dates (YYYY-MM-DD) in local time.
type Filter struct {
	Serial string `json:"serial"`
	From   string `json:"from"`
	To     string `json:"to"`
	Query  string `json:"query"`
	Sport  string `json:"sport"` // e.g. "running"; "" = all sports
}

const activityCols = `a.id, a.device_serial, a.file_name, a.start_time, a.sport, a.distance_m, a.elapsed_s, a.moving_s,
	coalesce(a.avg_hr,0), coalesce(a.max_hr,0), coalesce(a.avg_power,0), coalesce(a.avg_cadence,0),
	coalesce(a.te_aerobic,0), coalesce(a.te_anaerobic,0), a.workout_name, a.flags, coalesce(f.rpe,0)`

// ListActivities returns runs matching f, newest first.
func (s *Store) ListActivities(f Filter) ([]ActivityRow, error) {
	q := `SELECT ` + activityCols + ` FROM activities a LEFT JOIN feel f ON f.activity_id=a.id WHERE 1=1`
	var args []any
	if f.Serial != "" {
		q += ` AND a.device_serial=?`
		args = append(args, f.Serial)
	}
	if f.From != "" {
		t, err := time.ParseInLocation("2006-01-02", f.From, time.Local)
		if err != nil {
			return nil, err
		}
		q += ` AND a.start_time>=?`
		args = append(args, t.UTC().Format(timeFmt))
	}
	if f.To != "" {
		t, err := time.ParseInLocation("2006-01-02", f.To, time.Local)
		if err != nil {
			return nil, err
		}
		q += ` AND a.start_time<?`
		args = append(args, t.AddDate(0, 0, 1).UTC().Format(timeFmt))
	}
	if f.Sport != "" {
		q += ` AND a.sport=?`
		args = append(args, f.Sport)
	}
	if f.Query != "" {
		q += ` AND (a.workout_name LIKE ? OR a.file_name LIKE ?)`
		like := "%" + f.Query + "%"
		args = append(args, like, like)
	}
	q += ` ORDER BY a.start_time DESC`
	rows, err := s.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ActivityRow
	for rows.Next() {
		r, err := scanActivity(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// GetActivity returns one run and the path of its original .fit file.
func (s *Store) GetActivity(id int64) (ActivityRow, string, error) {
	row := s.db.QueryRow(`SELECT `+activityCols+` FROM activities a LEFT JOIN feel f ON f.activity_id=a.id WHERE a.id=?`, id)
	r, err := scanActivity(row)
	if err != nil {
		return r, "", err
	}
	return r, filepath.Join(s.Dir, "devices", r.DeviceSerial, "Activity", r.FileName), nil
}

type scanner interface{ Scan(...any) error }

const timeFmt = "2006-01-02T15:04:05Z"

func scanActivity(sc scanner) (ActivityRow, error) {
	var r ActivityRow
	var start, flags string
	err := sc.Scan(&r.ID, &r.DeviceSerial, &r.FileName, &start, &r.Sport, &r.DistanceM, &r.ElapsedS, &r.MovingS,
		&r.AvgHR, &r.MaxHR, &r.AvgPower, &r.AvgCadence, &r.TEAerobic, &r.TEAnaerobic, &r.WorkoutName, &flags, &r.RPE)
	if err != nil {
		return r, err
	}
	if r.Start, err = time.Parse(timeFmt, start); err != nil {
		return r, err
	}
	if err := json.Unmarshal([]byte(flags), &r.Flags); err != nil {
		return r, err
	}
	if r.Flags == nil {
		r.Flags = []analysis.Flag{}
	}
	return r, nil
}

// Feel is how the run felt, entered by the user.
type Feel struct {
	RPE  int    `json:"rpe"`  // 1-10, 0 = not set
	Feel int    `json:"feel"` // 1-5, 0 = not set
	Note string `json:"note"`
}

// GetFeel returns the saved feel of a run (zero value if none).
func (s *Store) GetFeel(id int64) (Feel, error) {
	var f Feel
	err := s.db.QueryRow(`SELECT coalesce(rpe,0), coalesce(feel,0), note FROM feel WHERE activity_id=?`, id).Scan(&f.RPE, &f.Feel, &f.Note)
	if errors.Is(err, sql.ErrNoRows) {
		return Feel{}, nil
	}
	return f, err
}

// SaveFeel stores RPE, feel and a note for a run.
func (s *Store) SaveFeel(id int64, f Feel) error {
	if f.RPE < 0 || f.RPE > 10 || f.Feel < 0 || f.Feel > 5 {
		return errors.New("rpe must be 0-10 and feel 0-5")
	}
	_, err := s.db.Exec(`INSERT INTO feel(activity_id, rpe, feel, note) VALUES(?,?,?,?)
		ON CONFLICT(activity_id) DO UPDATE SET rpe=excluded.rpe, feel=excluded.feel, note=excluded.note`,
		id, nullInt(f.RPE), nullInt(f.Feel), f.Note)
	return err
}

// BestEffort is the fastest time for a distance across a device's runs.
type BestEffort struct {
	DistanceM  float64   `json:"distanceM"`
	TimeS      float64   `json:"timeS"`
	ActivityID int64     `json:"activityId"`
	Start      time.Time `json:"start"`
}

// BestEfforts returns the best time per effort distance for a device.
func (s *Store) BestEfforts(serial string) ([]BestEffort, error) {
	rows, err := s.db.Query(`SELECT e.distance_m, e.time_s, a.id, a.start_time FROM efforts e
		JOIN activities a ON a.id=e.activity_id
		WHERE a.device_serial=? AND a.sport='running' AND e.time_s = (SELECT min(e2.time_s) FROM efforts e2
			JOIN activities a2 ON a2.id=e2.activity_id WHERE a2.device_serial=a.device_serial AND a2.sport='running' AND e2.distance_m=e.distance_m)
		GROUP BY e.distance_m ORDER BY e.distance_m`, serial)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []BestEffort
	for rows.Next() {
		var b BestEffort
		var start string
		if err := rows.Scan(&b.DistanceM, &b.TimeS, &b.ActivityID, &start); err != nil {
			return nil, err
		}
		b.Start, _ = time.Parse(timeFmt, start)
		out = append(out, b)
	}
	return out, rows.Err()
}

// Note is an event the watch does not know about (illness, travel, ...).
type Note struct {
	ID           int64  `json:"id"`
	DeviceSerial string `json:"deviceSerial"`
	Date         string `json:"date"` // YYYY-MM-DD
	Category     string `json:"category"`
	Text         string `json:"text"`
}

// ListNotes returns a device's notes, newest first.
func (s *Store) ListNotes(serial string) ([]Note, error) {
	rows, err := s.db.Query(`SELECT id, device_serial, date, category, text FROM notes WHERE device_serial=? ORDER BY date DESC, id DESC`, serial)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Note{}
	for rows.Next() {
		var n Note
		if err := rows.Scan(&n.ID, &n.DeviceSerial, &n.Date, &n.Category, &n.Text); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

// SaveNote inserts (ID 0) or updates a note and returns its id.
func (s *Store) SaveNote(n Note) (int64, error) {
	if _, err := time.Parse("2006-01-02", n.Date); err != nil {
		return 0, errors.New("date must be YYYY-MM-DD")
	}
	if n.DeviceSerial == "" {
		return 0, errors.New("device is required")
	}
	if n.ID == 0 {
		r, err := s.db.Exec(`INSERT INTO notes(device_serial, date, category, text) VALUES(?,?,?,?)`, n.DeviceSerial, n.Date, n.Category, n.Text)
		if err != nil {
			return 0, err
		}
		return r.LastInsertId()
	}
	_, err := s.db.Exec(`UPDATE notes SET date=?, category=?, text=? WHERE id=?`, n.Date, n.Category, n.Text, n.ID)
	return n.ID, err
}

// DeleteNote removes a note.
func (s *Store) DeleteNote(id int64) error {
	_, err := s.db.Exec(`DELETE FROM notes WHERE id=?`, id)
	return err
}

// Settings are the user's preferences.
type Settings struct {
	DeviceSerial string `json:"deviceSerial"` // watch shown by default
	HRZones      []int  `json:"hrZones"`      // upper bpm of zones 1-4 (zone 5 is above)
	EffLow       int    `json:"effLow"`       // HR band for the efficiency chart
	EffHigh      int    `json:"effHigh"`
	Units        string `json:"units"` // "km" or "mi"
	MapEnabled   bool   `json:"mapEnabled"`
	Theme        string `json:"theme"` // "system", "light" or "dark"
}

// DefaultSettings are used until the user saves their own.
func DefaultSettings() Settings {
	return Settings{HRZones: []int{120, 140, 158, 172}, EffLow: 140, EffHigh: 145, Units: "km", Theme: "system"}
}

// GetSettings returns saved settings, or defaults.
func (s *Store) GetSettings() (Settings, error) {
	st := DefaultSettings()
	var v string
	err := s.db.QueryRow(`SELECT value FROM meta WHERE key='settings'`).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return st, nil
	}
	if err != nil {
		return st, err
	}
	return st, json.Unmarshal([]byte(v), &st)
}

// SaveSettings stores settings after basic validation.
func (s *Store) SaveSettings(st Settings) error {
	if st.EffLow <= 0 || st.EffHigh <= st.EffLow {
		return errors.New("efficiency HR band must be low < high")
	}
	if st.Units != "km" && st.Units != "mi" {
		return errors.New("units must be km or mi")
	}
	if st.Theme != "system" && st.Theme != "light" && st.Theme != "dark" {
		return errors.New("theme must be system, light or dark")
	}
	b, err := json.Marshal(st)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(`INSERT INTO meta(key,value) VALUES('settings',?) ON CONFLICT(key) DO UPDATE SET value=excluded.value`, string(b))
	return err
}

// DeviceDir is where a device's files live.
func (s *Store) DeviceDir(serial string) string {
	return filepath.Join(s.Dir, "devices", serial)
}

func validSerial(serial string) error {
	if serial == "" || strings.ContainsAny(serial, `/\.`) {
		return errors.New("invalid device serial")
	}
	return nil
}

// DeleteDevice removes one watch's runs, notes and files. Other watches are untouched.
func (s *Store) DeleteDevice(serial string) error {
	if err := validSerial(serial); err != nil {
		return err
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, q := range []string{
		`DELETE FROM activities WHERE device_serial=?`,
		`DELETE FROM notes WHERE device_serial=?`,
		`DELETE FROM devices WHERE serial=?`,
	} {
		if _, err := tx.Exec(q, serial); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	return os.RemoveAll(s.DeviceDir(serial))
}

// ExportDevice writes a zip of one watch's original files to w.
func (s *Store) ExportDevice(serial string, w io.Writer) error {
	if err := validSerial(serial); err != nil {
		return err
	}
	root := s.DeviceDir(serial)
	zw := zip.NewWriter(w)
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		dst, err := zw.Create(filepath.ToSlash(rel))
		if err != nil {
			return err
		}
		src, err := os.Open(p)
		if err != nil {
			return err
		}
		defer src.Close()
		_, err = io.Copy(dst, src)
		return err
	})
	if err != nil {
		return err
	}
	return zw.Close()
}
