// Package config holds every tunable threshold used by fitdock's analysis.
// Keep all warning-rule numbers here (docs/spec.md section 5) so they can be
// changed in one place.
package config

import "time"

// Rules are the thresholds for the warning badges in docs/spec.md section 5.
type Rules struct {
	// StopSpeed is the speed (m/s) below which a record counts as stopped.
	StopSpeed float64
	// StopMinDuration is how long slow or missing data must last to count as a stop.
	StopMinDuration time.Duration
	// HROverFraction is the share of moving time above the HR ceiling that raises "HR เกินเป้า".
	HROverFraction float64
	// RestMinDrop is the minimum HR drop (bpm) a recovery step must reach.
	RestMinDrop int
	// ShortRepFraction is how much shorter a repeat may be than the previous one before it is noted.
	ShortRepFraction float64
	// PlanDeviationFraction is how far actual time or distance may differ from plan before flagging.
	PlanDeviationFraction float64
	// BestEffortDistances are the distances (m) for best-effort search.
	BestEffortDistances []float64
}

// Default returns the default thresholds from docs/spec.md section 5.
func Default() Rules {
	return Rules{
		StopSpeed:             0.5,
		StopMinDuration:       5 * time.Second,
		HROverFraction:        0.20,
		RestMinDrop:           15,
		ShortRepFraction:      0.05,
		PlanDeviationFraction: 0.15,
		BestEffortDistances:   []float64{1000, 5000, 10000, 21097.5},
	}
}
