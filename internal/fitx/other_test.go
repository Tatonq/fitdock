package fitx

import (
	"path/filepath"
	"testing"
)

func TestDecodeSchedule(t *testing.T) {
	a, err := DecodeAnyFile(fixture(t, filepath.Join("watch", "Schedule", "Schedule.fit")))
	if err != nil {
		t.Fatal(err)
	}
	if a.Kind != KindSchedule || len(a.Schedule) != 15 {
		t.Fatalf("kind=%s entries=%d, want schedule 15", a.Kind, len(a.Schedule))
	}
	first := a.Schedule[0]
	if first.WorkoutSerial != 1771509319 || first.Date.Format("2006-01-02") != "2026-11-29" || !first.Completed {
		t.Fatalf("first entry = %+v", first)
	}
}

func TestDecodeTotals(t *testing.T) {
	a, err := DecodeAnyFile(fixture(t, filepath.Join("watch", "Totals", "Totals.fit")))
	if err != nil {
		t.Fatal(err)
	}
	if a.Kind != KindTotals || len(a.Totals) != 4 {
		t.Fatalf("kind=%s totals=%d, want 4", a.Kind, len(a.Totals))
	}
	if r := a.Totals[0]; r.Sport != "running" || r.DistanceM != 624909 || r.Sessions != 72 {
		t.Fatalf("running total = %+v", r)
	}
}

func TestDecodeWorkoutFile(t *testing.T) {
	files, _ := filepath.Glob(filepath.Join("..", "..", "testdata", "local", "watch", "Workouts", "*.fit"))
	if len(files) == 0 {
		t.Skip("workout fixtures not present")
	}
	for _, p := range files {
		a, err := DecodeAnyFile(p)
		if err != nil {
			t.Fatalf("%s: %v", filepath.Base(p), err)
		}
		if a.Kind != KindWorkout || a.Workout.Name == "" || a.Workout.Serial == 0 {
			t.Fatalf("%s: %+v", filepath.Base(p), a)
		}
	}
}

func TestDecodeAnyActivity(t *testing.T) {
	a, err := DecodeAnyFile(fixture(t, "2026-12-02-18-03-51.fit"))
	if err != nil || a.Kind != KindActivity || a.Activity.StepLengthMM == 0 {
		t.Fatalf("kind=%v err=%v", a, err)
	}
}
