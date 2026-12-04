// Package fitx decodes a Garmin activity .fit file into the plain structs the
// rest of fitdock uses. GPS positions are deliberately not read.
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
)

// Step duration kinds.
const (
	DurTime     = "time"
	DurDistance = "distance"
	DurOpen     = "open"
	DurRepeat   = "repeat"
	DurOther    = "other"
)

// Intensity values shared by laps and workout steps.
const (
	IntActive   = "active"
	IntRest     = "rest"
	IntWarmup   = "warmup"
	IntCooldown = "cooldown"
	IntRecovery = "recovery"
	IntNone     = ""
)

// Activity is one decoded run.
type Activity struct {
	Serial      uint32
	Product     uint16
	Sport       string
	Start       time.Time
	DistanceM   float64
	ElapsedS    float64
	TimerS      float64
	AvgHR       int // 0 = no data
	MaxHR       int
	AvgPower    int
	AvgCadence  int
	TEAerobic   float64 // 0 = no data
	TEAnaerobic float64
	AvgTempC    *int // wrist sensor, nil = no data
	// Running dynamics, 0 = no data.
	StepLengthMM float64
	StanceTimeMS float64
	VertOscMM    float64
	VertRatio    float64
	WorkoutName  string
	Laps         []Lap
	Records      []Record
	Steps        []Step
}

// Lap is one lap as recorded by the watch.
type Lap struct {
	Index      int
	Start      time.Time
	ElapsedS   float64
	TimerS     float64
	DistanceM  float64
	AvgHR      int
	MaxHR      int
	AvgCadence int
	AvgPower   int
	Intensity  string
	StepIndex  int // -1 = not part of a workout
}

// End is the wall-clock end of the lap.
func (l Lap) End() time.Time {
	return l.Start.Add(time.Duration(l.ElapsedS * float64(time.Second)))
}

// Record is one sample. Fields set to -1 (or 0 for HR) mean "no data".
type Record struct {
	T         time.Time
	DistanceM float64 // -1 = no data
	SpeedMS   float64 // -1 = no data
	HR        int     // 0 = no data
	Cadence   int     // -1 = no data
	Power     int     // -1 = no data
}

// Step is one workout step as defined on the watch.
type Step struct {
	Index         int     `json:"index"`
	Name          string  `json:"name"`
	Intensity     string  `json:"intensity"`
	DurationType  string  `json:"durationType"`
	DurationValue float64 `json:"durationValue"` // seconds for time, metres for distance, 0 otherwise
	RepeatFrom    int     `json:"repeatFrom"`    // for repeat steps: first step index of the block
	RepeatCount   int     `json:"repeatCount"`   // for repeat steps: total times the block runs
	TargetHR      bool    `json:"targetHR"`
	TargetLow     int     `json:"targetLow"`  // bpm, 0 = none
	TargetHigh    int     `json:"targetHigh"` // bpm, 0 = none
}

// ErrNoSession means the file decoded but holds no activity session.
var ErrNoSession = errors.New("fit file has no session")

// Decode reads an activity file from disk.
func Decode(path string) (*Activity, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return DecodeReader(f)
}

// DecodeReader reads an activity from r. A damaged or truncated file returns
// an error; it never panics.
func DecodeReader(r io.Reader) (a *Activity, err error) {
	defer func() {
		if p := recover(); p != nil {
			a, err = nil, fmt.Errorf("decode panic: %v", p)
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
	act := filedef.NewActivity(data.Messages...)
	if len(act.Sessions) == 0 {
		return nil, ErrNoSession
	}
	return convert(act), nil
}

func convert(act *filedef.Activity) *Activity {
	s := act.Sessions[0]
	a := &Activity{
		Serial:      act.FileId.SerialNumber,
		Product:     act.FileId.Product,
		Sport:       s.Sport.String(),
		Start:       s.StartTime,
		DistanceM:   scaledU32(s.TotalDistance, 100),
		ElapsedS:    scaledU32(s.TotalElapsedTime, 1000),
		TimerS:      scaledU32(s.TotalTimerTime, 1000),
		AvgHR:       hr(s.AvgHeartRate),
		MaxHR:       hr(s.MaxHeartRate),
		AvgPower:    u16(s.AvgPower),
		AvgCadence:  u8(s.AvgCadence),
		TEAerobic:   te(s.TotalTrainingEffect),
		TEAnaerobic: te(s.TotalAnaerobicTrainingEffect),
	}
	a.StepLengthMM = scaledU16(s.AvgStepLength, 10)
	a.StanceTimeMS = scaledU16(s.AvgStanceTime, 10)
	a.VertOscMM = scaledU16(s.AvgVerticalOscillation, 10)
	a.VertRatio = scaledU16(s.AvgVerticalRatio, 100)
	if s.AvgTemperature != 0x7F {
		t := int(s.AvgTemperature)
		a.AvgTempC = &t
	}
	if len(act.Workouts) > 0 {
		a.WorkoutName = act.Workouts[0].WktName
	}
	for i, l := range act.Laps {
		step := -1
		if l.WktStepIndex != typedef.MessageIndexInvalid {
			step = int(l.WktStepIndex & typedef.MessageIndexMask)
		}
		a.Laps = append(a.Laps, Lap{
			Index:      i,
			Start:      l.StartTime,
			ElapsedS:   scaledU32(l.TotalElapsedTime, 1000),
			TimerS:     scaledU32(l.TotalTimerTime, 1000),
			DistanceM:  scaledU32(l.TotalDistance, 100),
			AvgHR:      hr(l.AvgHeartRate),
			MaxHR:      hr(l.MaxHeartRate),
			AvgCadence: u8(l.AvgCadence),
			AvgPower:   u16(l.AvgPower),
			Intensity:  intensity(l.Intensity),
			StepIndex:  step,
		})
	}
	for _, r := range act.Records {
		rec := Record{T: r.Timestamp, DistanceM: -1, SpeedMS: -1, HR: hr(r.HeartRate), Cadence: -1, Power: -1}
		if r.Distance != 0xFFFFFFFF {
			rec.DistanceM = float64(r.Distance) / 100
		}
		switch {
		case r.EnhancedSpeed != 0xFFFFFFFF:
			rec.SpeedMS = float64(r.EnhancedSpeed) / 1000
		case r.Speed != 0xFFFF:
			rec.SpeedMS = float64(r.Speed) / 1000
		}
		if r.Cadence != 0xFF {
			rec.Cadence = int(r.Cadence)
		}
		if r.Power != 0xFFFF {
			rec.Power = int(r.Power)
		}
		a.Records = append(a.Records, rec)
	}
	for _, w := range act.WorkoutSteps {
		a.Steps = append(a.Steps, step(w.MessageIndex, w.WktStepName, w.Notes, w.Intensity,
			w.DurationType, w.DurationValue, w.TargetType, w.TargetValue,
			w.CustomTargetValueLow, w.CustomTargetValueHigh))
	}
	return a
}

func step(idx typedef.MessageIndex, name, notes string, in typedef.Intensity,
	dt typedef.WktStepDuration, dv uint32, tt typedef.WktStepTarget, tv, lo, hi uint32) Step {
	st := Step{Index: int(idx & typedef.MessageIndexMask), Name: name, Intensity: intensity(in)}
	if st.Name == "" {
		st.Name = notes
	}
	switch dt {
	case typedef.WktStepDurationTime:
		st.DurationType, st.DurationValue = DurTime, float64(dv)/1000
	case typedef.WktStepDurationDistance:
		st.DurationType, st.DurationValue = DurDistance, float64(dv)/100
	case typedef.WktStepDurationOpen:
		st.DurationType = DurOpen
	case typedef.WktStepDurationRepeatUntilStepsCmplt:
		st.DurationType, st.RepeatFrom, st.RepeatCount = DurRepeat, int(dv), int(tv)
	default:
		st.DurationType = DurOther
	}
	// Custom HR targets on Forerunner 265 files hold plain bpm (checked against
	// step names such as "Rep 1360s 155-170bpm"). Values 1-100 would be %HRmax,
	// which fitdock does not convert, so they are ignored.
	if tt == typedef.WktStepTargetHeartRate && lo > 100 && hi > 100 && lo != 0xFFFFFFFF && hi != 0xFFFFFFFF {
		st.TargetHR, st.TargetLow, st.TargetHigh = true, int(lo), int(hi)
	}
	return st
}

func intensity(in typedef.Intensity) string {
	switch in {
	case typedef.IntensityActive:
		return IntActive
	case typedef.IntensityRest:
		return IntRest
	case typedef.IntensityWarmup:
		return IntWarmup
	case typedef.IntensityCooldown:
		return IntCooldown
	case typedef.IntensityRecovery:
		return IntRecovery
	}
	return IntNone
}

func scaledU32(v uint32, scale float64) float64 {
	if v == 0xFFFFFFFF {
		return 0
	}
	return float64(v) / scale
}

func scaledU16(v uint16, scale float64) float64 {
	if v == 0xFFFF {
		return 0
	}
	return float64(v) / scale
}

func hr(v uint8) int {
	if v == 0xFF {
		return 0
	}
	return int(v)
}

func u8(v uint8) int {
	if v == 0xFF {
		return 0
	}
	return int(v)
}

func u16(v uint16) int {
	if v == 0xFFFF {
		return 0
	}
	return int(v)
}

func te(v uint8) float64 {
	if v == 0xFF {
		return 0
	}
	return float64(v) / 10
}
