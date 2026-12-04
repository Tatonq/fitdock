package main

import (
	"math"
	"path/filepath"
	"sort"
	"time"

	"github.com/Tatonq/fitdock/internal/analysis"
	"github.com/Tatonq/fitdock/internal/config"
	"github.com/Tatonq/fitdock/internal/fitx"
	"github.com/Tatonq/fitdock/internal/store"
)

// View types returned to the frontend. Cadence is converted to steps per
// minute (FIT stores one-foot cadence for running).

// LapView is one lap for the split table.
type LapView struct {
	Index      int     `json:"index"`
	Intensity  string  `json:"intensity"`
	StepIndex  int     `json:"stepIndex"`
	DistanceM  float64 `json:"distanceM"`
	ElapsedS   float64 `json:"elapsedS"`
	MovingS    float64 `json:"movingS"`
	AvgHR      int     `json:"avgHR"`
	MaxHR      int     `json:"maxHR"`
	CadenceSPM int     `json:"cadenceSpm"`
	AvgPower   int     `json:"avgPower"`
}

// Dynamics are the running-form averages of a run.
type Dynamics struct {
	CadenceSPM   int     `json:"cadenceSpm"`
	StepLengthM  float64 `json:"stepLengthM"`
	StanceTimeMS float64 `json:"stanceTimeMs"`
	VertOscCM    float64 `json:"vertOscCm"`
	VertRatio    float64 `json:"vertRatio"`
}

// ActivityDetail is everything the run detail page shows.
type ActivityDetail struct {
	Row         store.ActivityRow     `json:"row"`
	Feel        store.Feel            `json:"feel"`
	Laps        []LapView             `json:"laps"`
	Steps       []fitx.Step           `json:"steps"`
	Occurrences []analysis.Occurrence `json:"occurrences"`
	Splits      []analysis.Split      `json:"splits"`
	Efforts     []analysis.Effort     `json:"efforts"`
	Flags       []analysis.Flag       `json:"flags"`
	Dynamics    Dynamics              `json:"dynamics"`
	TempC       *int                  `json:"tempC"` // wrist sensor
	PlannedS    float64               `json:"plannedS"`
	Stops       int                   `json:"stops"`
	StoppedS    float64               `json:"stoppedS"`
	FilePath    string                `json:"filePath"`
}

func buildDetail(row store.ActivityRow, path string, a *fitx.Activity, res analysis.Result, feel store.Feel) ActivityDetail {
	d := ActivityDetail{Row: row, Feel: feel, Steps: a.Steps, Occurrences: res.Occurrences, Splits: res.Splits,
		Efforts: res.Efforts, Flags: res.Flags, TempC: a.AvgTempC, PlannedS: res.PlannedS, Stops: len(res.Stops), FilePath: path}
	for _, s := range res.Stops {
		d.StoppedS += s.Seconds()
	}
	for _, l := range a.Laps {
		d.Laps = append(d.Laps, LapView{Index: l.Index, Intensity: l.Intensity, StepIndex: l.StepIndex, DistanceM: l.DistanceM,
			ElapsedS: l.ElapsedS, MovingS: l.TimerS, AvgHR: l.AvgHR, MaxHR: l.MaxHR, CadenceSPM: l.AvgCadence * 2, AvgPower: l.AvgPower})
	}
	d.Dynamics = Dynamics{CadenceSPM: a.AvgCadence * 2, StepLengthM: a.StepLengthMM / 1000, StanceTimeMS: a.StanceTimeMS,
		VertOscCM: a.VertOscMM / 10, VertRatio: a.VertRatio}
	if d.Steps == nil {
		d.Steps = []fitx.Step{}
	}
	if d.Laps == nil {
		d.Laps = []LapView{}
	}
	if d.Occurrences == nil {
		d.Occurrences = []analysis.Occurrence{}
	}
	if d.Splits == nil {
		d.Splits = []analysis.Split{}
	}
	if d.Efforts == nil {
		d.Efforts = []analysis.Effort{}
	}
	if d.Flags == nil {
		d.Flags = []analysis.Flag{}
	}
	return d
}

// Series is the per-second data for the charts, reduced to at most maxPoints.
type Series struct {
	T    []float64 `json:"t"`    // seconds since start
	Pace []float64 `json:"pace"` // s/km, 0 when stopped
	HR   []float64 `json:"hr"`   // 0 = no data
	Cad  []float64 `json:"cad"`  // steps per minute, 0 = no data
}

const maxPoints = 2000

func buildSeries(a *fitx.Activity, r config.Rules) Series {
	recs := a.Records
	s := Series{T: []float64{}, Pace: []float64{}, HR: []float64{}, Cad: []float64{}}
	if len(recs) == 0 {
		return s
	}
	bucket := int(math.Ceil(float64(len(recs)) / maxPoints))
	for i := 0; i < len(recs); i += bucket {
		end := min(i+bucket, len(recs))
		var sp, hr, cad, nsp, nhr, ncad float64
		for _, rec := range recs[i:end] {
			if rec.SpeedMS >= 0 {
				sp += rec.SpeedMS
				nsp++
			}
			if rec.HR > 0 {
				hr += float64(rec.HR)
				nhr++
			}
			if rec.Cadence > 0 {
				cad += float64(rec.Cadence * 2)
				ncad++
			}
		}
		pace := 0.0
		if nsp > 0 && sp/nsp >= r.StopSpeed {
			pace = 1000 / (sp / nsp)
		}
		s.T = append(s.T, recs[i].T.Sub(a.Start).Seconds())
		s.Pace = append(s.Pace, pace)
		s.HR = append(s.HR, avg(hr, nhr))
		s.Cad = append(s.Cad, avg(cad, ncad))
	}
	return s
}

func avg(sum, n float64) float64 {
	if n == 0 {
		return 0
	}
	return math.Round(sum / n)
}

// Week is one row of the weekly trend.
type Week struct {
	Start     string  `json:"start"` // Monday, YYYY-MM-DD local
	Runs      int     `json:"runs"`
	DistanceM float64 `json:"distanceM"`
	MovingS   float64 `json:"movingS"`
	TE        float64 `json:"te"`       // sum of aerobic training effect
	Warnings  int     `json:"warnings"` // non-info flags
	Scheduled int     `json:"scheduled"`
	Completed int     `json:"completed"`
}

func weekStart(t time.Time) time.Time {
	t = t.In(time.Local)
	wd := (int(t.Weekday()) + 6) % 7 // Monday = 0
	y, m, d := t.Date()
	return time.Date(y, m, d-wd, 0, 0, 0, 0, time.Local)
}

func buildWeeks(rows []store.ActivityRow, sched []fitx.ScheduleEntry) []Week {
	by := map[string]*Week{}
	get := func(t time.Time) *Week {
		k := weekStart(t).Format("2006-01-02")
		if by[k] == nil {
			by[k] = &Week{Start: k}
		}
		return by[k]
	}
	for _, r := range rows {
		w := get(r.Start)
		w.Runs++
		w.DistanceM += r.DistanceM
		w.MovingS += r.MovingS
		w.TE += r.TEAerobic
		for _, f := range r.Flags {
			if !f.Info {
				w.Warnings++
			}
		}
	}
	for _, e := range sched {
		w := get(time.Date(e.Date.Year(), e.Date.Month(), e.Date.Day(), 12, 0, 0, 0, time.Local))
		w.Scheduled++
		if e.Completed {
			w.Completed++
		}
	}
	out := make([]Week, 0, len(by))
	for _, w := range by {
		out = append(out, *w)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Start < out[j].Start })
	return out
}

// EffPoint is a run's average pace while HR was inside the chosen band.
type EffPoint struct {
	ActivityID int64   `json:"activityId"`
	Date       string  `json:"date"`
	Morning    bool    `json:"morning"`
	PaceS      float64 `json:"paceS"` // s/km inside the band
	SecondsIn  float64 `json:"secondsIn"`
}

// efficiency needs at least this much running inside the band to count.
const minEffSeconds = 120

func effPoint(row store.ActivityRow, a *fitx.Activity, lo, hi int, r config.Rules) (EffPoint, bool) {
	var dist, secs float64
	recs := a.Records
	for i := 0; i+1 < len(recs); i++ {
		x, y := recs[i], recs[i+1]
		dt := y.T.Sub(x.T)
		if x.HR < lo || x.HR > hi || x.SpeedMS < r.StopSpeed || dt >= r.StopMinDuration {
			continue
		}
		secs += dt.Seconds()
		dist += x.SpeedMS * dt.Seconds()
	}
	if secs < minEffSeconds || dist <= 0 {
		return EffPoint{}, false
	}
	local := row.Start.In(time.Local)
	return EffPoint{ActivityID: row.ID, Date: local.Format("2006-01-02"), Morning: local.Hour() < 12,
		PaceS: secs / dist * 1000, SecondsIn: secs}, true
}

// PlanDay is one planned or extra run in the plan week.
type PlanDay struct {
	Date       string `json:"date"`
	Name       string `json:"name"`
	Status     string `json:"status"` // done, skipped, upcoming, extra
	ActivityID int64  `json:"activityId"`
}

func buildPlanWeek(monday time.Time, sched []fitx.ScheduleEntry, names map[uint32]string, rows []store.ActivityRow, today time.Time) []PlanDay {
	end := monday.AddDate(0, 0, 7)
	byDate := map[string][]store.ActivityRow{}
	for _, r := range rows {
		d := r.Start.In(time.Local).Format("2006-01-02")
		byDate[d] = append(byDate[d], r)
	}
	used := map[int64]bool{}
	todayStr := today.In(time.Local).Format("2006-01-02")
	var out []PlanDay
	for _, e := range sched {
		local := time.Date(e.Date.Year(), e.Date.Month(), e.Date.Day(), 0, 0, 0, 0, time.Local)
		if local.Before(monday) || !local.Before(end) {
			continue
		}
		d := local.Format("2006-01-02")
		p := PlanDay{Date: d, Name: names[e.WorkoutSerial]}
		for _, r := range byDate[d] {
			if !used[r.ID] {
				p.Status, p.ActivityID = "done", r.ID
				used[r.ID] = true
				if p.Name == "" {
					p.Name = r.WorkoutName
				}
				break
			}
		}
		if p.Status == "" {
			if d < todayStr {
				p.Status = "skipped"
			} else {
				p.Status = "upcoming"
			}
		}
		if p.Name == "" && p.Status == "done" {
			p.Name = "วิ่งตามแผนแล้ว (นาฬิกาไม่ได้บันทึกชื่อ workout)"
		}
		if p.Name == "" {
			p.Name = "workout ที่ไม่รู้ชื่อ (ไฟล์ไม่อยู่ในนาฬิกา)"
		}
		out = append(out, p)
	}
	for d, rs := range byDate {
		t, _ := time.ParseInLocation("2006-01-02", d, time.Local)
		if t.Before(monday) || !t.Before(end) {
			continue
		}
		for _, r := range rs {
			if !used[r.ID] {
				name := r.WorkoutName
				if name == "" {
					name = "วิ่งนอกแผน"
				}
				out = append(out, PlanDay{Date: d, Name: name, Status: "extra", ActivityID: r.ID})
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Date < out[j].Date })
	return out
}

// workoutNames maps workout serial -> name from the device's Workouts folder.
func workoutNames(dir string) map[uint32]string {
	out := map[uint32]string{}
	files, _ := filepath.Glob(filepath.Join(dir, "Workouts", "*.fit"))
	for _, f := range files {
		if w, err := fitx.DecodeAnyFile(f); err == nil && w.Workout != nil {
			out[w.Workout.Serial] = w.Workout.Name
		}
	}
	return out
}

func readSchedule(dir string) []fitx.ScheduleEntry {
	a, err := fitx.DecodeAnyFile(filepath.Join(dir, "Schedule", "Schedule.fit"))
	if err != nil || a.Kind != fitx.KindSchedule {
		return nil
	}
	return a.Schedule
}

func readTotals(dir string) []fitx.Total {
	a, err := fitx.DecodeAnyFile(filepath.Join(dir, "Totals", "Totals.fit"))
	if err != nil || a.Kind != fitx.KindTotals {
		return []fitx.Total{}
	}
	return a.Totals
}
