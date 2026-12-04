package main

import (
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Tatonq/fitdock/internal/analysis"
	"github.com/Tatonq/fitdock/internal/config"
	"github.com/Tatonq/fitdock/internal/device"
	"github.com/Tatonq/fitdock/internal/fitx"
	"github.com/Tatonq/fitdock/internal/store"
)

func bangkok(t *testing.T) {
	t.Helper()
	loc, err := time.LoadLocation("Asia/Bangkok")
	if err != nil {
		t.Skip("tzdata missing")
	}
	old := time.Local
	time.Local = loc
	t.Cleanup(func() { time.Local = old })
}

func row(id int64, local string, km float64, flags int) store.ActivityRow {
	ts, _ := time.ParseInLocation("2006-01-02 15:04", local, time.Local)
	r := store.ActivityRow{ID: id, Start: ts.UTC(), DistanceM: km * 1000}
	for i := 0; i < flags; i++ {
		r.Flags = append(r.Flags, analysisFlag(false))
	}
	r.Flags = append(r.Flags, analysisFlag(true)) // info flags are not warnings
	return r
}

func TestWeeksGroupMondayToSunday(t *testing.T) {
	bangkok(t)
	rows := []store.ActivityRow{
		row(1, "2026-12-01 17:35", 5.25, 1),
		row(2, "2026-12-02 18:03", 11.64, 2),
		row(3, "2026-12-03 18:06", 15.01, 0),
		row(4, "2026-11-29 05:13", 16.26, 1), // Sunday -> previous week
	}
	weeks := buildWeeks(rows, nil)
	if len(weeks) != 2 || weeks[1].Start != "2026-11-30" {
		t.Fatalf("weeks = %+v", weeks)
	}
	w := weeks[1]
	if w.Runs != 3 || math.Abs(w.DistanceM-31900) > 50 || w.Warnings != 3 {
		t.Fatalf("week of 30 Nov = %+v", w)
	}
}

func TestPlanWeekStatuses(t *testing.T) {
	bangkok(t)
	monday := time.Date(2026, 11, 30, 0, 0, 0, 0, time.Local)
	day := func(d int) time.Time { return time.Date(2026, 12, d, 0, 0, 0, 0, time.UTC) }
	sched := []fitx.ScheduleEntry{
		{WorkoutSerial: 1, Date: day(1)}, {WorkoutSerial: 2, Date: day(2)},
		{WorkoutSerial: 3, Date: day(5)}, {WorkoutSerial: 4, Date: day(3)},
	}
	names := map[uint32]string{1: "Easy 8", 2: "MP 2x4", 3: "Easy 5"}
	rows := []store.ActivityRow{row(10, "2026-12-01 17:35", 5.25, 0), row(11, "2026-12-02 18:03", 11.64, 0), row(12, "2026-12-04 07:00", 3, 0)}
	today := time.Date(2026, 12, 4, 12, 0, 0, 0, time.Local)
	got := buildPlanWeek(monday, sched, names, rows, today)
	want := map[string]string{"2026-12-01": "done", "2026-12-02": "done", "2026-12-03": "skipped", "2026-12-04": "extra", "2026-12-05": "upcoming"}
	if len(got) != 5 {
		t.Fatalf("plan = %+v", got)
	}
	for _, p := range got {
		if want[p.Date] != p.Status {
			t.Errorf("%s: status %s, want %s (%+v)", p.Date, p.Status, want[p.Date], p)
		}
	}
	if got[0].Name != "Easy 8" || got[0].ActivityID != 10 {
		t.Errorf("first = %+v", got[0])
	}
}

// End to end on the copied watch folder: plan week of 30 Nov from the real Schedule.fit.
func TestPlanWeekFromWatchFixture(t *testing.T) {
	bangkok(t)
	src := filepath.Join("testdata", "local", "watch")
	if _, err := os.Stat(filepath.Join(src, "GarminDevice.xml")); err != nil {
		t.Skip("watch fixture not present")
	}
	s, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if _, err := device.ImportFolder(s, src); err != nil {
		t.Fatal(err)
	}
	a := &App{store: s, rules: config.Default(), effMemo: map[[3]int64]*EffPoint{}}
	plan, err := a.WeekPlan("3528758183", "2026-12-02")
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("plan: %+v", plan)
	var done int
	for _, p := range plan {
		if p.Status == "done" {
			done++
		}
	}
	if len(plan) < 4 || done != 2 {
		t.Fatalf("want 2 done runs (1 and 2 Dec) in the week, got %+v", plan)
	}
	stats, err := a.GetStats("3528758183")
	if err != nil || len(stats.Totals) != 4 || len(stats.Best) == 0 {
		t.Fatalf("stats = %+v, %v", stats, err)
	}
	eff, err := a.Efficiency("3528758183")
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("efficiency points: %+v", eff)
}

func TestSeriesIsBounded(t *testing.T) {
	p := filepath.Join("testdata", "local", "2026-11-29-05-13-45.fit")
	act, err := fitx.Decode(p)
	if err != nil {
		t.Skip("fixture not present")
	}
	s := buildSeries(act, config.Default())
	if len(s.T) == 0 || len(s.T) > maxPoints || len(s.T) != len(s.HR) {
		t.Fatalf("series length %d / %d", len(s.T), len(s.HR))
	}
}

func analysisFlag(info bool) analysis.Flag { return analysis.Flag{Kind: "x", Info: info} }

// A plan entry stores its calendar day in UTC fields; in a zone west of UTC it
// must still land in the same Monday-Sunday week (here Monday 30 Nov).
func TestWeeksScheduleDayInWesternZone(t *testing.T) {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Skip("tzdata missing")
	}
	old := time.Local
	time.Local = loc
	defer func() { time.Local = old }()
	weeks := buildWeeks(nil, []fitx.ScheduleEntry{{Date: time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC)}})
	if len(weeks) != 1 || weeks[0].Start != "2026-11-30" || weeks[0].Scheduled != 1 {
		t.Fatalf("weeks = %+v", weeks)
	}
}
