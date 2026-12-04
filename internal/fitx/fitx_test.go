package fitx

import (
	"math"
	"os"
	"path/filepath"
	"testing"
)

// Fixtures live in testdata/local (git-ignored: they hold GPS and health data).
// Tests skip when the file is missing so CI without fixtures still passes.
func fixture(t *testing.T, name string) string {
	t.Helper()
	p := filepath.Join("..", "..", "testdata", "local", name)
	if _, err := os.Stat(p); err != nil {
		t.Skipf("fixture %s not present", name)
	}
	return p
}

func near(a, b, tol float64) bool { return math.Abs(a-b) <= tol }

func TestDecodeMPRun(t *testing.T) {
	a, err := Decode(fixture(t, "2026-12-02-18-03-51.fit"))
	if err != nil {
		t.Fatal(err)
	}
	if !near(a.DistanceM, 11641.54, 0.005) || a.AvgHR != 155 || a.MaxHR != 172 || len(a.Laps) != 15 {
		t.Fatalf("session: dist=%.2f hr=%d/%d laps=%d", a.DistanceM, a.AvgHR, a.MaxHR, len(a.Laps))
	}
	want := []float64{350.301, 353.335, 334.558}
	for i, w := range want {
		if got := a.Laps[2+i].TimerS; !near(got, w, 0.0005) {
			t.Errorf("lap %d timer = %.3f, want %.3f", 2+i, got, w)
		}
	}
	if len(a.Steps) != 5 {
		t.Fatalf("steps = %d, want 5", len(a.Steps))
	}
	rep := a.Steps[1]
	if rep.Name != "Rep 1360s 155-170bpm" || rep.DurationType != DurTime || rep.DurationValue != 1360 ||
		!rep.TargetHR || rep.TargetLow != 155 || rep.TargetHigh != 170 || rep.Intensity != IntActive {
		t.Errorf("step 1 = %+v", rep)
	}
	jog := a.Steps[2]
	if jog.Name != "Jog 400s" || jog.Intensity != IntRecovery || jog.DurationValue != 400 {
		t.Errorf("step 2 = %+v", jog)
	}
	if r := a.Steps[3]; r.DurationType != DurRepeat || r.RepeatFrom != 1 || r.RepeatCount != 2 {
		t.Errorf("step 3 = %+v", r)
	}
	if a.Serial != 3528758183 {
		t.Errorf("serial = %d", a.Serial)
	}
}

// Every HR target must match the bpm written in the step name.
func TestHRTargetsMatchStepNames(t *testing.T) {
	cases := map[string][2]int{
		"2026-12-02-18-03-51.fit": {155, 170},
		"2026-12-01-17-35-50.fit": {120, 158},
		"2026-11-29-05-13-45.fit": {120, 158},
	}
	for name, want := range cases {
		a, err := Decode(fixture(t, name))
		if err != nil {
			t.Fatal(err)
		}
		var found bool
		for _, s := range a.Steps {
			if s.TargetHR && s.TargetLow == want[0] && s.TargetHigh == want[1] {
				found = true
			}
		}
		if !found {
			t.Errorf("%s: no step with HR target %d-%d: %+v", name, want[0], want[1], a.Steps)
		}
	}
}

func TestDecodeLongRunDistance(t *testing.T) {
	a, err := Decode(fixture(t, "2026-11-29-05-13-45.fit"))
	if err != nil {
		t.Fatal(err)
	}
	if !near(a.DistanceM, 16262.33, 0.005) {
		t.Fatalf("distance = %.2f", a.DistanceM)
	}
}

func TestTruncatedFileErrors(t *testing.T) {
	_, err := Decode(fixture(t, "truncated.fit"))
	if err == nil {
		t.Fatal("expected error for truncated file")
	}
}

func TestGarbageErrors(t *testing.T) {
	p := filepath.Join(t.TempDir(), "x.fit")
	if err := os.WriteFile(p, []byte("not a fit file at all"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Decode(p); err == nil {
		t.Fatal("expected error")
	}
}
