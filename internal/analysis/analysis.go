// Package analysis turns a decoded activity into splits, stops, warning flags
// and best efforts, following docs/spec.md section 5. All thresholds come from
// internal/config.
package analysis

import (
	"fmt"
	"math"
	"time"

	"github.com/Tatonq/fitdock/internal/config"
	"github.com/Tatonq/fitdock/internal/fitx"
)

// Flag kinds (docs/spec.md 5.2).
const (
	FlagStops      = "stops"        // หยุด X ครั้ง
	FlagHROver     = "hr_over"      // HR เกินเป้า
	FlagRestNoDrop = "rest_no_drop" // พักไม่ลง
	FlagShortRep   = "short_rep"    // ระยะขาด (info only)
	FlagUnderPlan  = "under_plan"   // วิ่งต่ำกว่าแผน
	FlagOverPlan   = "over_plan"    // วิ่งเกินแผน
)

// Flag is one warning badge.
type Flag struct {
	Kind       string  `json:"kind"`
	Info       bool    `json:"info"`       // informational, not a warning
	Occurrence int     `json:"occurrence"` // index into Result.Occurrences, -1 = whole run
	Count      int     `json:"count,omitempty"`
	Value      float64 `json:"value,omitempty"` // drop bpm, fraction, or deviation
	Message    string  `json:"message"`
}

// Interval is a span of wall-clock time.
type Interval struct {
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
}

// Seconds is the interval length.
func (i Interval) Seconds() float64 { return i.End.Sub(i.Start).Seconds() }

// Occurrence is one run of a workout step, built from consecutive laps that
// share a step index. A run without a workout is one active occurrence.
type Occurrence struct {
	StepIndex  int       `json:"stepIndex"` // -1 = no workout
	StepName   string    `json:"stepName"`
	Intensity  string    `json:"intensity"`
	Repeat     int       `json:"repeat"` // 1 for the first time this step runs
	Start      time.Time `json:"start"`
	End        time.Time `json:"end"`
	DistanceM  float64   `json:"distanceM"`
	ElapsedS   float64   `json:"elapsedS"`
	MovingS    float64   `json:"movingS"`
	AvgHR      int       `json:"avgHR"`
	MinHR      int       `json:"minHR"`
	MaxHR      int       `json:"maxHR"`
	EndHR      int       `json:"endHR"`
	TargetLow  int       `json:"targetLow"`
	TargetHigh int       `json:"targetHigh"`
	AboveS     float64   `json:"aboveS"` // moving time above TargetHigh
	PlannedS   float64   `json:"plannedS"`
	PlannedM   float64   `json:"plannedM"`
}

// Split is one kilometre (the last one may be partial).
type Split struct {
	Km        int     `json:"km"`
	DistanceM float64 `json:"distanceM"`
	ElapsedS  float64 `json:"elapsedS"`
	MovingS   float64 `json:"movingS"`
	AvgHR     int     `json:"avgHR"`
}

// Effort is the fastest time found for a distance.
type Effort struct {
	DistanceM float64   `json:"distanceM"`
	TimeS     float64   `json:"timeS"`
	Start     time.Time `json:"start"`
}

// Result is the full analysis of one activity.
type Result struct {
	MovingS     float64      `json:"movingS"`
	Stops       []Interval   `json:"stops"`
	Occurrences []Occurrence `json:"occurrences"`
	Splits      []Split      `json:"splits"`
	Flags       []Flag       `json:"flags"`
	Efforts     []Effort     `json:"efforts"`
	PlannedS    float64      `json:"plannedS"` // 0 = plan not time-based
	PlannedM    float64      `json:"plannedM"` // 0 = plan not distance-based
}

// Analyze runs every calculation in docs/spec.md section 5.
func Analyze(a *fitx.Activity, r config.Rules) Result {
	stopped := stoppedPairs(a.Records, r)
	res := Result{
		MovingS: movingSeconds(a.Records, stopped, time.Time{}, time.Time{}),
		Stops:   stopIntervals(a.Records, stopped),
	}
	res.Occurrences = occurrences(a, stopped)
	res.Splits = splits(a.Records, stopped)
	res.Efforts = bestEfforts(a.Records, r.BestEffortDistances)
	res.PlannedS, res.PlannedM = plan(a.Steps)
	res.Flags = flags(&res, r)
	return res
}

// stoppedPairs marks each record pair (i, i+1) that belongs to a stop: speed
// below r.StopSpeed or a timestamp gap, lasting at least r.StopMinDuration.
func stoppedPairs(recs []fitx.Record, r config.Rules) []bool {
	n := len(recs) - 1
	if n < 1 {
		return nil
	}
	slow := make([]bool, n)
	for i := 0; i < n; i++ {
		dt := recs[i+1].T.Sub(recs[i].T)
		sp := recs[i].SpeedMS
		slow[i] = dt >= r.StopMinDuration || (sp >= 0 && sp < r.StopSpeed)
	}
	out := make([]bool, n)
	for i := 0; i < n; {
		if !slow[i] {
			i++
			continue
		}
		j := i
		for j < n && slow[j] {
			j++
		}
		if recs[j].T.Sub(recs[i].T) >= r.StopMinDuration {
			for k := i; k < j; k++ {
				out[k] = true
			}
		}
		i = j
	}
	return out
}

func stopIntervals(recs []fitx.Record, stopped []bool) []Interval {
	var out []Interval
	for i := 0; i < len(stopped); {
		if !stopped[i] {
			i++
			continue
		}
		j := i
		for j < len(stopped) && stopped[j] {
			j++
		}
		out = append(out, Interval{Start: recs[i].T, End: recs[j].T})
		i = j
	}
	return out
}

// inWindow reports whether t is in [from, to). Zero bounds are open.
func inWindow(t, from, to time.Time) bool {
	return (from.IsZero() || !t.Before(from)) && (to.IsZero() || t.Before(to))
}

func movingSeconds(recs []fitx.Record, stopped []bool, from, to time.Time) float64 {
	var s float64
	for i := 0; i < len(stopped); i++ {
		if !stopped[i] && inWindow(recs[i].T, from, to) {
			s += recs[i+1].T.Sub(recs[i].T).Seconds()
		}
	}
	return s
}

func occurrences(a *fitx.Activity, stopped []bool) []Occurrence {
	steps := map[int]fitx.Step{}
	for _, s := range a.Steps {
		steps[s.Index] = s
	}
	var occ []Occurrence
	hasWorkout := false
	for _, l := range a.Laps {
		if l.StepIndex >= 0 {
			hasWorkout = true
			break
		}
	}
	if !hasWorkout || len(a.Laps) == 0 {
		end := a.Start.Add(time.Duration(a.ElapsedS * float64(time.Second)))
		occ = []Occurrence{{StepIndex: -1, Intensity: fitx.IntActive, Repeat: 1, Start: a.Start, End: end,
			DistanceM: a.DistanceM, ElapsedS: a.ElapsedS}}
	} else {
		// A lap without a step index inside a workout (e.g. a few metres after
		// the last step) belongs to the step before it.
		stepOf := make([]int, len(a.Laps))
		for k, l := range a.Laps {
			stepOf[k] = l.StepIndex
			if stepOf[k] < 0 && k > 0 {
				stepOf[k] = stepOf[k-1]
			}
		}
		seen := map[int]int{}
		for i := 0; i < len(a.Laps); {
			j := i
			for j+1 < len(a.Laps) && stepOf[j+1] == stepOf[i] {
				j++
			}
			o := Occurrence{StepIndex: stepOf[i], Intensity: a.Laps[i].Intensity,
				Start: a.Laps[i].Start, End: a.Laps[j].End()}
			for k := i; k <= j; k++ {
				o.DistanceM += a.Laps[k].DistanceM
				o.ElapsedS += a.Laps[k].ElapsedS
			}
			if st, ok := steps[o.StepIndex]; ok {
				o.StepName = st.Name
				if st.Intensity != fitx.IntNone {
					o.Intensity = st.Intensity
				}
				if st.TargetHR {
					o.TargetLow, o.TargetHigh = st.TargetLow, st.TargetHigh
				}
				switch st.DurationType {
				case fitx.DurTime:
					o.PlannedS = st.DurationValue
				case fitx.DurDistance:
					o.PlannedM = st.DurationValue
				}
			}
			seen[o.StepIndex]++
			o.Repeat = seen[o.StepIndex]
			occ = append(occ, o)
			i = j + 1
		}
	}
	for k := range occ {
		fillHR(&occ[k], a.Records, stopped)
	}
	return occ
}

func fillHR(o *Occurrence, recs []fitx.Record, stopped []bool) {
	o.MovingS = movingSeconds(recs, stopped, o.Start, o.End)
	var sum, w float64
	o.MinHR = math.MaxInt
	for i, rec := range recs {
		if !inWindow(rec.T, o.Start, o.End) || rec.HR == 0 {
			continue
		}
		o.EndHR = rec.HR
		o.MinHR = min(o.MinHR, rec.HR)
		o.MaxHR = max(o.MaxHR, rec.HR)
		if i < len(stopped) && !stopped[i] {
			dt := recs[i+1].T.Sub(rec.T).Seconds()
			sum += float64(rec.HR) * dt
			w += dt
			if o.TargetHigh > 0 && rec.HR > o.TargetHigh {
				o.AboveS += dt
			}
		}
	}
	if o.MinHR == math.MaxInt {
		o.MinHR = 0
	}
	if w > 0 {
		o.AvgHR = int(math.Round(sum / w))
	}
}

func splits(recs []fitx.Record, stopped []bool) []Split {
	var out []Split
	cur := Split{Km: 1}
	var hrSum, hrW, startDist float64
	started := false
	for i := 0; i < len(stopped); i++ {
		a, b := recs[i], recs[i+1]
		if a.DistanceM < 0 || b.DistanceM < 0 {
			continue
		}
		if !started {
			startDist, started = a.DistanceM, true
		}
		dt := b.T.Sub(a.T).Seconds()
		cur.ElapsedS += dt
		if !stopped[i] {
			cur.MovingS += dt
			if a.HR > 0 {
				hrSum += float64(a.HR) * dt
				hrW += dt
			}
		}
		if b.DistanceM-startDist >= float64(cur.Km)*1000 {
			cur.DistanceM = 1000
			if hrW > 0 {
				cur.AvgHR = int(math.Round(hrSum / hrW))
			}
			out = append(out, cur)
			cur, hrSum, hrW = Split{Km: cur.Km + 1}, 0, 0
		}
	}
	if started {
		last := recs[len(recs)-1].DistanceM - startDist - float64(cur.Km-1)*1000
		if last > 1 && cur.ElapsedS > 0 {
			cur.DistanceM = last
			if hrW > 0 {
				cur.AvgHR = int(math.Round(hrSum / hrW))
			}
			out = append(out, cur)
		}
	}
	return out
}

// bestEfforts finds the shortest elapsed time covering each distance.
func bestEfforts(recs []fitx.Record, distances []float64) []Effort {
	var pts []fitx.Record
	for _, r := range recs {
		if r.DistanceM >= 0 {
			pts = append(pts, r)
		}
	}
	var out []Effort
	for _, d := range distances {
		best := Effort{DistanceM: d, TimeS: math.Inf(1)}
		i := 0
		for j := range pts {
			for i+1 < j && pts[j].DistanceM-pts[i+1].DistanceM >= d {
				i++
			}
			if pts[j].DistanceM-pts[i].DistanceM >= d {
				if t := pts[j].T.Sub(pts[i].T).Seconds(); t < best.TimeS {
					best.TimeS, best.Start = t, pts[i].T
				}
			}
		}
		if !math.IsInf(best.TimeS, 1) {
			out = append(out, best)
		}
	}
	return out
}

// plan returns the planned total time (all-time workouts) or distance
// (all-distance workouts), with repeats expanded. Mixed or open plans return 0, 0.
func plan(steps []fitx.Step) (seconds, metres float64) {
	if len(steps) == 0 {
		return 0, 0
	}
	byIdx := map[int]fitx.Step{}
	maxIdx := 0
	for _, s := range steps {
		byIdx[s.Index] = s
		maxIdx = max(maxIdx, s.Index)
	}
	var seq []fitx.Step
	for i := 0; i <= maxIdx; i++ {
		s, ok := byIdx[i]
		if !ok {
			continue
		}
		if s.DurationType != fitx.DurRepeat {
			seq = append(seq, s)
			continue
		}
		for n := 1; n < s.RepeatCount; n++ {
			for k := s.RepeatFrom; k < i; k++ {
				if b, ok := byIdx[k]; ok && b.DurationType != fitx.DurRepeat {
					seq = append(seq, b)
				}
			}
		}
	}
	allTime, allDist := true, true
	for _, s := range seq {
		allTime = allTime && s.DurationType == fitx.DurTime
		allDist = allDist && s.DurationType == fitx.DurDistance
	}
	for _, s := range seq {
		switch {
		case allTime:
			seconds += s.DurationValue
		case allDist:
			metres += s.DurationValue
		}
	}
	return seconds, metres
}

func flags(res *Result, r config.Rules) []Flag {
	var out []Flag
	// หยุด X ครั้ง: stops that start inside an active occurrence.
	stops := 0
	for _, s := range res.Stops {
		for _, o := range res.Occurrences {
			if o.Intensity == fitx.IntActive && inWindow(s.Start, o.Start, o.End) {
				stops++
				break
			}
		}
	}
	if stops > 0 {
		out = append(out, Flag{Kind: FlagStops, Occurrence: -1, Count: stops,
			Message: fmt.Sprintf("หยุด %d ครั้ง", stops)})
	}
	for i, o := range res.Occurrences {
		if o.TargetHigh > 0 && o.MovingS > 0 {
			if f := o.AboveS / o.MovingS; f > r.HROverFraction {
				out = append(out, Flag{Kind: FlagHROver, Occurrence: i, Value: f,
					Message: fmt.Sprintf("HR เกินเป้า %d bpm %.0f%% ของเวลา", o.TargetHigh, f*100)})
			}
		}
		if o.Intensity == fitx.IntRecovery && i > 0 {
			prev := res.Occurrences[i-1]
			if prev.Intensity == fitx.IntActive && prev.EndHR > 0 && o.MinHR > 0 {
				if drop := prev.EndHR - o.MinHR; drop < r.RestMinDrop {
					out = append(out, Flag{Kind: FlagRestNoDrop, Occurrence: i, Value: float64(drop),
						Message: fmt.Sprintf("พักไม่ลง: HR ลดแค่ %d bpm (%d → ต่ำสุด %d)", drop, prev.EndHR, o.MinHR)})
				}
			}
		}
		if o.Repeat > 1 && o.PlannedS > 0 {
			for j := i - 1; j >= 0; j-- {
				p := res.Occurrences[j]
				if p.StepIndex == o.StepIndex {
					if p.DistanceM > 0 && o.DistanceM < p.DistanceM*(1-r.ShortRepFraction) {
						out = append(out, Flag{Kind: FlagShortRep, Info: true, Occurrence: i, Value: p.DistanceM - o.DistanceM,
							Message: fmt.Sprintf("ระยะขาด %.0f ม. เทียบรอบก่อน", p.DistanceM-o.DistanceM)})
					}
					break
				}
			}
		}
	}
	var actual, planned float64
	unit := ""
	switch {
	case res.PlannedS > 0:
		actual, planned, unit = res.MovingS, res.PlannedS, "เวลา"
	case res.PlannedM > 0:
		for _, o := range res.Occurrences {
			actual += o.DistanceM
		}
		planned, unit = res.PlannedM, "ระยะ"
	}
	if planned > 0 {
		dev := (actual - planned) / planned
		switch {
		case dev < -r.PlanDeviationFraction:
			out = append(out, Flag{Kind: FlagUnderPlan, Occurrence: -1, Value: dev,
				Message: fmt.Sprintf("วิ่งต่ำกว่าแผน: %sน้อยกว่าแผน %.0f%%", unit, -dev*100)})
		case dev > r.PlanDeviationFraction:
			out = append(out, Flag{Kind: FlagOverPlan, Occurrence: -1, Value: dev,
				Message: fmt.Sprintf("วิ่งเกินแผน: %sมากกว่าแผน %.0f%%", unit, dev*100)})
		}
	}
	return out
}
