// Pure HR rules for the fitdock data field (docs/watch-datafield.md section 2-4).
// This file must not use Toybox.Activity, Toybox.Sensor or Toybox.Graphics so it
// can be unit-tested without a watch: every input arrives as a parameter.
import Toybox.Lang;

// Kind of the current workout step, mapped from the watch by FitdockField.
module StepKind {
    const ACTIVE = 0;    // main work, or a run without a workout
    const RECOVERY = 1;  // recovery / rest step
    const OTHER = 2;     // warmup, cooldown
}

// Status shown on the field.
module HrStatus {
    const NO_HR = 0;
    const OK = 1;
    const HIGH = 2;
    const LOW = 3;
    const REC = 4;
    const REC_SLOW = 5;
}

// Thresholds; defaults match internal/config of the desktop app.
class HrConfig {
    public var easyCeiling as Number = 158;
    public var easyFloor as Number = 120;
    public var restMinDrop as Number = 15;     // bpm
    public var restWindowS as Number = 60;     // seconds before judging a recovery
    public var holdS as Number = 15;           // seconds outside target before warning

    function initialize() {
    }
}

class HrLogic {
    private var _cfg as HrConfig;
    private var _outSince as Number or Null = null;   // second when HR left the target
    private var _outDir as Number = 0;                // 1 = above, -1 = below
    private var _lastKind as Number = StepKind.OTHER;
    private var _lastActiveHr as Number = 0;          // HR at the end of the last active step
    private var _recStart as Number or Null = null;
    private var _recMin as Number = 0;
    private var _recRef as Number = 0;                // HR when the recovery started

    // Outputs of the last update().
    public var status as Number = HrStatus.NO_HR;
    public var delta as Number = 0;   // bpm over/under target, or the HR drop in recovery
    public var low as Number = 0;     // target shown on screen
    public var high as Number = 0;
    public var changed as Boolean = false; // status became HIGH or REC_SLOW on this update (vibrate)

    function initialize(cfg as HrConfig) {
        _cfg = cfg;
    }

    // t: seconds since start, hr: bpm (0 = no signal), kind: StepKind,
    // targetLow/targetHigh: HR target of the step in bpm (0 = none).
    function update(t as Number, hr as Number, kind as Number, targetLow as Number, targetHigh as Number) as Void {
        var before = status;
        if (kind != StepKind.RECOVERY) {
            _recStart = null;
        }
        if (hr <= 0) {
            status = HrStatus.NO_HR;
            delta = 0;
            _outSince = null;
            _lastKind = kind;
            changed = false;
            return;
        }

        if (kind == StepKind.RECOVERY) {
            updateRecovery(t, hr);
        } else {
            low = targetLow > 0 ? targetLow : _cfg.easyFloor;
            high = targetHigh > 0 ? targetHigh : _cfg.easyCeiling;
            updateTarget(t, hr, kind);
            if (kind == StepKind.ACTIVE) {
                _lastActiveHr = hr;
            }
        }
        _lastKind = kind;
        changed = status != before && (status == HrStatus.HIGH || status == HrStatus.REC_SLOW);
    }

    private function updateTarget(t as Number, hr as Number, kind as Number) as Void {
        var dir = 0;
        if (hr > high) {
            dir = 1;
        } else if (hr < low && kind == StepKind.ACTIVE) {
            dir = -1;   // LOW only matters in the main work
        }
        if (dir == 0) {
            _outSince = null;
            status = HrStatus.OK;
            delta = 0;
            return;
        }
        if (_outSince == null || _outDir != dir) {
            _outSince = t;
            _outDir = dir;
        }
        if (t - (_outSince as Number) >= _cfg.holdS) {
            status = dir > 0 ? HrStatus.HIGH : HrStatus.LOW;
            delta = dir > 0 ? hr - high : low - hr;
        } else {
            status = HrStatus.OK;
            delta = 0;
        }
    }

    // Same rule as the desktop "พักไม่ลง": the lowest HR in the recovery must be
    // at least restMinDrop below the HR at the end of the previous active step.
    private function updateRecovery(t as Number, hr as Number) as Void {
        if (_recStart == null) {
            _recStart = t;
            _recRef = _lastActiveHr > 0 ? _lastActiveHr : hr;
            _recMin = hr;
        }
        if (hr < _recMin) {
            _recMin = hr;
        }
        delta = _recRef - _recMin;
        if (t - (_recStart as Number) >= _cfg.restWindowS && delta < _cfg.restMinDrop) {
            status = HrStatus.REC_SLOW;
        } else {
            status = HrStatus.REC;
        }
        _outSince = null;
    }
}
