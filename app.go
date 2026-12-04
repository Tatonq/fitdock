package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/Tatonq/fitdock/internal/analysis"
	"github.com/Tatonq/fitdock/internal/config"
	"github.com/Tatonq/fitdock/internal/device"
	"github.com/Tatonq/fitdock/internal/fitx"
	"github.com/Tatonq/fitdock/internal/store"
)

// running is the sport that trends, plan and stats are computed for.
const running = "running"

// App holds the open library. Every exported method is callable from the
// frontend through Wails bindings.
type App struct {
	ctx   context.Context
	store *store.Store
	rules config.Rules
	err   error

	mu      sync.Mutex
	effMemo map[[3]int64]*EffPoint // (activity id, lo, hi) -> point or nil
}

// NewApp opens the library in the default data dir.
func NewApp() *App {
	a := &App{rules: config.Default(), effMemo: map[[3]int64]*EffPoint{}}
	dir, err := store.DefaultDir()
	if err == nil {
		a.store, err = store.Open(dir)
	}
	a.err = err
	return a
}

func (a *App) startup(ctx context.Context) { a.ctx = ctx }

func (a *App) shutdown(context.Context) {
	if a.store != nil {
		a.store.Close()
	}
}

func (a *App) ready() error {
	if a.err != nil {
		return fmt.Errorf("เปิดคลังข้อมูลไม่ได้: %w", a.err)
	}
	return nil
}

// LibraryDir is where fitdock keeps its data.
func (a *App) LibraryDir() string {
	if a.store == nil {
		return ""
	}
	return a.store.Dir
}

// Version returns the build version.
func (a *App) Version() string { return version }

// Devices lists watches in the library.
func (a *App) Devices() ([]store.Device, error) {
	if err := a.ready(); err != nil {
		return nil, err
	}
	ds, err := a.store.Devices()
	if ds == nil {
		ds = []store.Device{}
	}
	return ds, err
}

// serial resolves "" to the device chosen in settings, or the newest one.
func (a *App) serial(s string) string {
	if s != "" {
		return s
	}
	if st, err := a.store.GetSettings(); err == nil && st.DeviceSerial != "" {
		return st.DeviceSerial
	}
	if ds, err := a.store.Devices(); err == nil && len(ds) > 0 {
		return ds[0].Serial
	}
	return ""
}

// GetSettings returns the user's settings.
func (a *App) GetSettings() (store.Settings, error) {
	if err := a.ready(); err != nil {
		return store.Settings{}, err
	}
	return a.store.GetSettings()
}

// SaveSettings stores the user's settings.
func (a *App) SaveSettings(s store.Settings) error {
	if err := a.ready(); err != nil {
		return err
	}
	return a.store.SaveSettings(s)
}

// ImportFolder asks for a folder and imports every .fit file in it.
// A cancelled dialog returns an empty result.
func (a *App) ImportFolder() (device.Result, error) {
	if err := a.ready(); err != nil {
		return device.Result{}, err
	}
	dir, err := runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{Title: "เลือกโฟลเดอร์ที่มีไฟล์ .fit"})
	if err != nil || dir == "" {
		return device.Result{Errors: []string{}}, err
	}
	return device.ImportFolder(a.store, dir)
}

// ImportFiles imports files dropped onto the window.
func (a *App) ImportFiles(paths []string) (device.Result, error) {
	if err := a.ready(); err != nil {
		return device.Result{}, err
	}
	return device.ImportFiles(a.store, paths, ""), nil
}

// DetectWatches lists Garmin watches plugged in now.
func (a *App) DetectWatches() ([]device.Watch, error) {
	ws, err := device.ListWatches()
	if ws == nil {
		ws = []device.Watch{}
	}
	return ws, err
}

// PullWatch copies new files from a plugged-in watch. Progress is sent as the
// "pull:progress" event with {done, total}.
func (a *App) PullWatch(w device.Watch) (device.Result, error) {
	if err := a.ready(); err != nil {
		return device.Result{}, err
	}
	r, err := device.Pull(a.store, w, func(done, total int) {
		if a.ctx != nil {
			runtime.EventsEmit(a.ctx, "pull:progress", map[string]int{"done": done, "total": total})
		}
	})
	if r.Errors == nil {
		r.Errors = []string{}
	}
	return r, err
}

// ListActivities returns runs matching the filter, newest first.
func (a *App) ListActivities(f store.Filter) ([]store.ActivityRow, error) {
	if err := a.ready(); err != nil {
		return nil, err
	}
	f.Serial = a.serial(f.Serial)
	rows, err := a.store.ListActivities(f)
	if rows == nil {
		rows = []store.ActivityRow{}
	}
	return rows, err
}

func (a *App) load(id int64) (store.ActivityRow, string, *fitx.Activity, error) {
	row, path, err := a.store.GetActivity(id)
	if err != nil {
		return row, "", nil, err
	}
	act, err := fitx.Decode(path)
	return row, path, act, err
}

// GetActivity returns everything the run detail page shows.
func (a *App) GetActivity(id int64) (ActivityDetail, error) {
	if err := a.ready(); err != nil {
		return ActivityDetail{}, err
	}
	row, path, act, err := a.load(id)
	if err != nil {
		return ActivityDetail{}, err
	}
	feel, err := a.store.GetFeel(id)
	if err != nil {
		return ActivityDetail{}, err
	}
	return buildDetail(row, path, act, analysis.Analyze(act, a.rules), feel), nil
}

// GetSeries returns chart data for a run.
func (a *App) GetSeries(id int64) (Series, error) {
	if err := a.ready(); err != nil {
		return Series{}, err
	}
	_, _, act, err := a.load(id)
	if err != nil {
		return Series{}, err
	}
	return buildSeries(act, a.rules), nil
}

// SaveFeel stores RPE, feel and a note for a run.
func (a *App) SaveFeel(id int64, f store.Feel) error {
	if err := a.ready(); err != nil {
		return err
	}
	return a.store.SaveFeel(id, f)
}

// Weekly returns weekly totals for a device.
func (a *App) Weekly(serial string) ([]Week, error) {
	if err := a.ready(); err != nil {
		return nil, err
	}
	serial = a.serial(serial)
	rows, err := a.store.ListActivities(store.Filter{Serial: serial, Sport: running})
	if err != nil {
		return nil, err
	}
	return buildWeeks(rows, readSchedule(a.store.DeviceDir(serial))), nil
}

// Efficiency returns, per run, the pace while HR was inside the settings band.
func (a *App) Efficiency(serial string) ([]EffPoint, error) {
	if err := a.ready(); err != nil {
		return nil, err
	}
	st, err := a.store.GetSettings()
	if err != nil {
		return nil, err
	}
	rows, err := a.store.ListActivities(store.Filter{Serial: a.serial(serial), Sport: running})
	if err != nil {
		return nil, err
	}
	out := []EffPoint{}
	for i := len(rows) - 1; i >= 0; i-- { // oldest first
		row := rows[i]
		key := [3]int64{row.ID, int64(st.EffLow), int64(st.EffHigh)}
		a.mu.Lock()
		p, seen := a.effMemo[key]
		a.mu.Unlock()
		if !seen {
			_, _, act, err := a.load(row.ID)
			if err != nil {
				continue
			}
			if pt, ok := effPoint(row, act, st.EffLow, st.EffHigh, a.rules); ok {
				p = &pt
			}
			a.mu.Lock()
			a.effMemo[key] = p
			a.mu.Unlock()
		}
		if p != nil {
			out = append(out, *p)
		}
	}
	return out, nil
}

// WeekPlan returns the planned and extra runs of the week containing date (YYYY-MM-DD; "" = today).
func (a *App) WeekPlan(serial, date string) ([]PlanDay, error) {
	if err := a.ready(); err != nil {
		return nil, err
	}
	day := time.Now()
	if date != "" {
		var err error
		if day, err = time.ParseInLocation("2006-01-02", date, time.Local); err != nil {
			return nil, err
		}
	}
	serial = a.serial(serial)
	monday := weekStart(day)
	rows, err := a.store.ListActivities(store.Filter{Serial: serial, Sport: running,
		From: monday.Format("2006-01-02"), To: monday.AddDate(0, 0, 6).Format("2006-01-02")})
	if err != nil {
		return nil, err
	}
	dir := a.store.DeviceDir(serial)
	out := buildPlanWeek(monday, readSchedule(dir), workoutNames(dir), rows, time.Now())
	if out == nil {
		out = []PlanDay{}
	}
	return out, nil
}

// Stats holds watch totals and best efforts.
type Stats struct {
	Totals []fitx.Total       `json:"totals"`
	Best   []store.BestEffort `json:"best"`
}

// GetStats returns totals from the watch and best efforts from the library.
func (a *App) GetStats(serial string) (Stats, error) {
	if err := a.ready(); err != nil {
		return Stats{}, err
	}
	serial = a.serial(serial)
	best, err := a.store.BestEfforts(serial)
	if best == nil {
		best = []store.BestEffort{}
	}
	return Stats{Totals: readTotals(a.store.DeviceDir(serial)), Best: best}, err
}

// Notes lists a device's notes.
func (a *App) Notes(serial string) ([]store.Note, error) {
	if err := a.ready(); err != nil {
		return nil, err
	}
	return a.store.ListNotes(a.serial(serial))
}

// SaveNote creates or updates a note.
func (a *App) SaveNote(n store.Note) (int64, error) {
	if err := a.ready(); err != nil {
		return 0, err
	}
	n.DeviceSerial = a.serial(n.DeviceSerial)
	return a.store.SaveNote(n)
}

// DeleteNote removes a note.
func (a *App) DeleteNote(id int64) error {
	if err := a.ready(); err != nil {
		return err
	}
	return a.store.DeleteNote(id)
}

// ExportDevice saves a zip of one watch's original files. Returns the saved
// path, or "" if the user cancelled.
func (a *App) ExportDevice(serial string) (string, error) {
	if err := a.ready(); err != nil {
		return "", err
	}
	serial = a.serial(serial)
	if serial == "" {
		return "", errors.New("ยังไม่มีข้อมูลนาฬิกาในโปรแกรม นำเข้ารันก่อน")
	}
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title: "ส่งออกไฟล์ .fit", DefaultFilename: "fitdock-" + serial + ".zip"})
	if err != nil || path == "" {
		return "", err
	}
	f, err := os.Create(path)
	if err != nil {
		return "", err
	}
	if err := a.store.ExportDevice(serial, f); err != nil {
		f.Close()
		os.Remove(path)
		return "", err
	}
	return path, f.Close()
}

// DeleteDevice removes one watch's data from the library (never from the watch).
func (a *App) DeleteDevice(serial string) error {
	if err := a.ready(); err != nil {
		return err
	}
	if serial == "" {
		return errors.New("ไม่ได้เลือกนาฬิกา")
	}
	a.mu.Lock()
	a.effMemo = map[[3]int64]*EffPoint{}
	a.mu.Unlock()
	return a.store.DeleteDevice(serial)
}
