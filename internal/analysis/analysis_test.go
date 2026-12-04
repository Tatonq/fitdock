package analysis

import (
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Tatonq/fitdock/internal/config"
	"github.com/Tatonq/fitdock/internal/fitx"
)

var t0 = time.Date(2026, 12, 2, 11, 0, 0, 0, time.UTC)

// recs builds 1 Hz records: speed and HR per second.
func recs(speeds []float64, hrs []int) []fitx.Record {
	var out []fitx.Record
	d := 0.0
	for i := range speeds {
		out = append(out, fitx.Record{T: t0.Add(time.Duration(i) * time.Second), DistanceM: d, SpeedMS: speeds[i], HR: hrs[i], Cadence: -1, Power: -1})
		d += speeds[i]
	}
	return out
}

func repeat(v float64, n int) []float64 {
	out := make([]float64, n)
	for i := range out {
		out[i] = v
	}
	return out
}

func repeatInt(v, n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = v
	}
	return out
}

func TestStopNeedsMinDuration(t *testing.T) {
	r := config.Default()
	sp := append(append(append(repeat(3, 20), repeat(0, 4)...), repeat(3, 20)...), repeat(0, 6)...)
	sp = append(sp, repeat(3, 10)...)
	got := stopIntervals(recs(sp, repeatInt(140, len(sp))), stoppedPairs(recs(sp, repeatInt(140, len(sp))), r))
	if len(got) != 1 || got[0].Seconds() != 6 {
		t.Fatalf("want one 6 s stop, got %+v", got)
	}
}

func TestTimestampGapIsStop(t *testing.T) {
	r := config.Default()
	rs := recs(repeat(3, 30), repeatInt(140, 30))
	for i := 15; i < len(rs); i++ { // auto-pause: 20 s with no records
		rs[i].T = rs[i].T.Add(20 * time.Second)
	}
	got := stopIntervals(rs, stoppedPairs(rs, r))
	if len(got) != 1 || got[0].Seconds() != 21 {
		t.Fatalf("want one 21 s stop, got %+v", got)
	}
	if m := movingSeconds(rs, stoppedPairs(rs, r), time.Time{}, time.Time{}); m != 28 {
		t.Fatalf("moving = %v, want 28", m)
	}
}

// workout: active 60 s (HR target 150-160), recovery 60 s.
func restActivity(recoveryHR []int) *fitx.Activity {
	hrs := append(repeatInt(165, 60), recoveryHR...)
	a := &fitx.Activity{Start: t0, ElapsedS: 120, Records: recs(repeat(3, 120), hrs)}
	a.Steps = []fitx.Step{
		{Index: 0, Intensity: fitx.IntActive, DurationType: fitx.DurTime, DurationValue: 60, TargetHR: true, TargetLow: 150, TargetHigh: 160},
		{Index: 1, Intensity: fitx.IntRecovery, DurationType: fitx.DurTime, DurationValue: 60},
	}
	a.Laps = []fitx.Lap{
		{Index: 0, Start: t0, ElapsedS: 60, DistanceM: 180, Intensity: fitx.IntActive, StepIndex: 0},
		{Index: 1, Start: t0.Add(60 * time.Second), ElapsedS: 60, DistanceM: 180, Intensity: fitx.IntRecovery, StepIndex: 1},
	}
	return a
}

func hasFlag(res Result, kind string) bool {
	for _, f := range res.Flags {
		if f.Kind == kind {
			return true
		}
	}
	return false
}

func TestRestUsesMinimumHR(t *testing.T) {
	// HR dips to 140 (drop 25) then climbs back to 160 before the next rep:
	// minimum counts, so no flag.
	dip := append(append(repeatInt(150, 20), repeatInt(140, 20)...), repeatInt(160, 20)...)
	if res := Analyze(restActivity(dip), config.Default()); hasFlag(res, FlagRestNoDrop) {
		t.Fatalf("unexpected rest flag: %+v", res.Flags)
	}
	// HR never drops more than 10: flag.
	flat := repeatInt(155, 60)
	if res := Analyze(restActivity(flat), config.Default()); !hasFlag(res, FlagRestNoDrop) {
		t.Fatalf("missing rest flag: %+v", res.Flags)
	}
}

func TestHROverFlag(t *testing.T) {
	// active HR 165 for the whole step, ceiling 160: 100% above.
	res := Analyze(restActivity(repeatInt(130, 60)), config.Default())
	if !hasFlag(res, FlagHROver) {
		t.Fatalf("missing hr_over: %+v", res.Flags)
	}
}

func TestPlanExpandsRepeats(t *testing.T) {
	steps := []fitx.Step{
		{Index: 0, DurationType: fitx.DurTime, DurationValue: 720},
		{Index: 1, DurationType: fitx.DurTime, DurationValue: 1360},
		{Index: 2, DurationType: fitx.DurTime, DurationValue: 400},
		{Index: 3, DurationType: fitx.DurRepeat, RepeatFrom: 1, RepeatCount: 2},
		{Index: 4, DurationType: fitx.DurTime, DurationValue: 300},
	}
	if s, m := plan(steps); s != 4540 || m != 0 {
		t.Fatalf("plan = %v s %v m, want 4540 s", s, m)
	}
	mixed := append(steps, fitx.Step{Index: 5, DurationType: fitx.DurDistance, DurationValue: 1000})
	if s, m := plan(mixed); s != 0 || m != 0 {
		t.Fatalf("mixed plan should be skipped, got %v %v", s, m)
	}
}

func TestBestEffort(t *testing.T) {
	sp := append(repeat(2, 600), repeat(4, 600)...) // fast second half
	got := bestEfforts(recs(sp, repeatInt(140, len(sp))), []float64{1000})
	if len(got) != 1 || got[0].TimeS != 250 {
		t.Fatalf("best 1 km = %+v, want 250 s", got)
	}
}

// --- golden tests on real files (skipped when fixtures are absent) ---

func load(t *testing.T, name string) *fitx.Activity {
	t.Helper()
	p := filepath.Join("..", "..", "testdata", "local", name)
	if _, err := os.Stat(p); err != nil {
		t.Skipf("fixture %s not present", name)
	}
	a, err := fitx.Decode(p)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func TestGoldenMPRunRestFlags(t *testing.T) {
	res := Analyze(load(t, "2026-12-02-18-03-51.fit"), config.Default())
	var recov []Occurrence
	flagged := map[int]bool{}
	for _, f := range res.Flags {
		if f.Kind == FlagRestNoDrop {
			flagged[f.Occurrence] = true
		}
	}
	var flags []bool
	for i, o := range res.Occurrences {
		if o.Intensity == fitx.IntRecovery {
			recov = append(recov, o)
			flags = append(flags, flagged[i])
			prev := res.Occurrences[i-1]
			t.Logf("recovery %d: end HR of rep %d, min HR %d, drop %d, flagged %v", len(recov), prev.EndHR, o.MinHR, prev.EndHR-o.MinHR, flagged[i])
		}
	}
	if len(recov) != 2 {
		t.Fatalf("recoveries = %d, want 2", len(recov))
	}
	if flags[0] || !flags[1] {
		t.Fatalf("rest flags = %v, want [false true]", flags)
	}
	if res.PlannedS != 4540 {
		t.Fatalf("planned = %v, want 4540", res.PlannedS)
	}
}

func TestGoldenLongRunStopsAndUnderPlan(t *testing.T) {
	res := Analyze(load(t, "2026-11-29-05-13-45.fit"), config.Default())
	var stops int
	for _, f := range res.Flags {
		if f.Kind == FlagStops {
			stops = f.Count
		}
	}
	t.Logf("stops in active steps = %d, moving %.0f s, planned %.0f s", stops, res.MovingS, res.PlannedS)
	if stops == 0 {
		t.Fatal("expected stops > 0")
	}
	if res.PlannedS != 9720 || !hasFlag(res, FlagUnderPlan) {
		t.Fatalf("planned=%v flags=%+v", res.PlannedS, res.Flags)
	}
}

func TestGoldenEasyRunUnderPlan(t *testing.T) {
	res := Analyze(load(t, "2026-12-01-17-35-50.fit"), config.Default())
	t.Logf("moving %.0f s, planned %.0f s", res.MovingS, res.PlannedS)
	if res.PlannedS != 3560 || !hasFlag(res, FlagUnderPlan) {
		t.Fatalf("planned=%v flags=%+v", res.PlannedS, res.Flags)
	}
}

func TestGoldenSplitsCoverDistance(t *testing.T) {
	a := load(t, "2026-12-02-18-03-51.fit")
	res := Analyze(a, config.Default())
	var d float64
	for _, s := range res.Splits {
		d += s.DistanceM
	}
	if math.Abs(d-a.DistanceM) > 20 || len(res.Splits) != 12 {
		t.Fatalf("splits: %d covering %.1f m, activity %.1f m", len(res.Splits), d, a.DistanceM)
	}
}

func TestTrailingLapJoinsLastStep(t *testing.T) {
	res := Analyze(load(t, "2026-12-02-18-03-51.fit"), config.Default())
	last := res.Occurrences[len(res.Occurrences)-1]
	if len(res.Occurrences) != 6 || last.Intensity != fitx.IntCooldown || last.StepIndex != 4 {
		t.Fatalf("occurrences = %d, last = %+v", len(res.Occurrences), last)
	}
}
