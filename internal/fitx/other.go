package fitx

import (
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/muktihari/fit/decoder"
	"github.com/muktihari/fit/profile/filedef"
	"github.com/muktihari/fit/profile/typedef"
	"github.com/muktihari/fit/proto"
)

// File kinds fitdock understands.
const (
	KindActivity = "activity"
	KindWorkout  = "workout"
	KindSchedule = "schedule"
	KindTotals   = "totals"
	KindOther    = "other"
)

// Workout is a workout file from GARMIN/Workouts. Serial is the workout id
// that Schedule entries point to.
type Workout struct {
	Serial  uint32
	Name    string
	Created time.Time
	Steps   []Step
}

// ScheduleEntry is one planned workout from GARMIN/Schedule/Schedule.fit.
type ScheduleEntry struct {
	WorkoutSerial uint32
	Date          time.Time
	Completed     bool
}

// Total is one line of GARMIN/Totals/Totals.fit. Sport "" is all sports.
type Total struct {
	Sport     string  `json:"sport"`
	DistanceM float64 `json:"distanceM"`
	TimerS    float64 `json:"timerS"`
	Sessions  int     `json:"sessions"`
}

// Any is a decoded file of any supported kind; only the field for Kind is set.
type Any struct {
	Kind     string
	Activity *Activity
	Workout  *Workout
	Schedule []ScheduleEntry
	Totals   []Total
}

// DecodeAnyFile opens path and decodes it by its FIT file type.
func DecodeAnyFile(path string) (*Any, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return DecodeAny(f)
}

// DecodeAny decodes any supported FIT file. Damaged files return an error.
func DecodeAny(r io.Reader) (out *Any, err error) {
	defer func() {
		if p := recover(); p != nil {
			out, err = nil, fmt.Errorf("decode panic: %v", p)
		}
	}()
	dec := decoder.New(r)
	if !dec.Next() {
		return nil, errors.New("not a fit file")
	}
	data, err := dec.Decode()
	if err != nil {
		return nil, fmt.Errorf("decode: %w", err)
	}
	switch fileType(data) {
	case typedef.FileActivity:
		act := filedef.NewActivity(data.Messages...)
		if len(act.Sessions) == 0 {
			return nil, ErrNoSession
		}
		return &Any{Kind: KindActivity, Activity: convert(act)}, nil
	case typedef.FileWorkout:
		w := filedef.NewWorkout(data.Messages...)
		out := &Workout{Serial: w.FileId.SerialNumber, Created: w.FileId.TimeCreated}
		if w.Workout != nil {
			out.Name = w.Workout.WktName
		}
		for _, s := range w.WorkoutSteps {
			out.Steps = append(out.Steps, step(s.MessageIndex, s.WktStepName, s.Notes, s.Intensity,
				s.DurationType, s.DurationValue, s.TargetType, s.TargetValue, s.CustomTargetValueLow, s.CustomTargetValueHigh))
		}
		return &Any{Kind: KindWorkout, Workout: out}, nil
	case typedef.FileSchedules:
		s := filedef.NewSchedules(data.Messages...)
		var es []ScheduleEntry
		for _, e := range s.Schedules {
			es = append(es, ScheduleEntry{WorkoutSerial: e.SerialNumber, Date: e.ScheduledTime, Completed: e.Completed == typedef.BoolTrue})
		}
		return &Any{Kind: KindSchedule, Schedule: es}, nil
	case typedef.FileTotals:
		t := filedef.NewTotals(data.Messages...)
		var ts []Total
		for _, e := range t.Totals {
			sport := ""
			if e.Sport != typedef.SportInvalid {
				sport = e.Sport.String()
			}
			ts = append(ts, Total{Sport: sport, DistanceM: float64(e.Distance), TimerS: float64(e.TimerTime), Sessions: int(e.Sessions)})
		}
		return &Any{Kind: KindTotals, Totals: ts}, nil
	}
	return &Any{Kind: KindOther}, nil
}

func fileType(data *proto.FIT) typedef.File {
	for _, m := range data.Messages {
		if m.Num != 0 { // file_id
			continue
		}
		for _, f := range m.Fields {
			if f.Num == 0 { // type
				return typedef.File(f.Value.Uint8())
			}
		}
	}
	return typedef.FileInvalid
}
