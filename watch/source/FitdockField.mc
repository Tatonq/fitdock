// Reads the watch and draws the field. All decisions live in HrLogic.
// The workout-step API names below (Activity.getCurrentWorkoutStep,
// WorkoutStepInfo.intensity/step, WorkoutIntervalStep, WorkoutStep.targetType/
// targetValueLow/High, the WORKOUT_* constants) are checked against the SDK 9.3
// docs (API Level 3.2.0, Forerunner 265 listed). Every use is guarded with `has`.
import Toybox.Activity;
import Toybox.Application;
import Toybox.Attention;
import Toybox.Graphics;
import Toybox.Lang;
import Toybox.WatchUi;

class FitdockField extends WatchUi.DataField {
    private var _logic as HrLogic;
    private var _cfg as HrConfig;

    function initialize() {
        DataField.initialize();
        _cfg = new HrConfig();
        loadSettings();
        _logic = new HrLogic(_cfg);
    }

    function loadSettings() as Void {
        _cfg.easyCeiling = prop("easyCeiling", _cfg.easyCeiling);
        _cfg.easyFloor = prop("easyFloor", _cfg.easyFloor);
        _cfg.restMinDrop = prop("restMinDrop", _cfg.restMinDrop);
        _cfg.restWindowS = prop("restWindowS", _cfg.restWindowS);
        _cfg.holdS = prop("holdS", _cfg.holdS);
    }

    private function prop(key as String, fallback as Number) as Number {
        var v = Application.Properties.getValue(key);
        return v instanceof Number ? v as Number : fallback;
    }

    function compute(info as Activity.Info) as Void {
        var hr = info.currentHeartRate != null ? info.currentHeartRate as Number : 0;
        var t = info.timerTime != null ? (info.timerTime as Number) / 1000 : 0;
        var kind = StepKind.ACTIVE;
        var lo = 0;
        var hi = 0;
        if (Activity has :getCurrentWorkoutStep) {
            var stepInfo = Activity.getCurrentWorkoutStep();
            if (stepInfo != null) {
                kind = stepKind(stepInfo);
                var step = stepInfo.step;
                // Steps inside a repeat block come as a WorkoutIntervalStep that
                // holds the active and rest steps; pick the one we are in.
                if (step instanceof Activity.WorkoutIntervalStep) {
                    step = kind == StepKind.RECOVERY ? step.restStep : step.activeStep;
                }
                if (step != null && (step has :targetType) && step.targetType == Activity.WORKOUT_STEP_TARGET_HEART_RATE) {
                    lo = bpm(step.targetValueLow);
                    hi = bpm(step.targetValueHigh);
                }
            }
        }
        _logic.update(t, hr, kind, lo, hi);
        if (_logic.changed && (Attention has :vibrate) && Application.Properties.getValue("vibrate") != false) {
            Attention.vibrate([new Attention.VibeProfile(50, 300)]);
        }
    }

    // FIT stores custom HR targets as plain bpm on Forerunner 265 files; values
    // 1-100 would be %HRmax which this field does not convert (treated as no target).
    private function bpm(v) as Number {
        return (v instanceof Number && v > 100) ? v as Number : 0;
    }

    private function stepKind(stepInfo) as Number {
        if (!(stepInfo has :intensity)) {
            return StepKind.ACTIVE;
        }
        var i = stepInfo.intensity;
        if (i == Activity.WORKOUT_INTENSITY_RECOVERY || i == Activity.WORKOUT_INTENSITY_REST) {
            return StepKind.RECOVERY;
        }
        if (i == Activity.WORKOUT_INTENSITY_WARMUP || i == Activity.WORKOUT_INTENSITY_COOLDOWN) {
            return StepKind.OTHER;
        }
        return StepKind.ACTIVE;
    }

    function onUpdate(dc as Graphics.Dc) as Void {
        var bg = getBackgroundColor();
        dc.setColor(Graphics.COLOR_TRANSPARENT, bg);
        dc.clear();
        var w = dc.getWidth();
        var h = dc.getHeight();
        var s = _logic.status;
        dc.setColor(statusColor(bg), Graphics.COLOR_TRANSPARENT);
        dc.drawText(w / 2, h * 0.30, Graphics.FONT_NUMBER_MEDIUM, s == HrStatus.NO_HR ? "--" : currentHr(),
            Graphics.TEXT_JUSTIFY_CENTER | Graphics.TEXT_JUSTIFY_VCENTER);
        dc.drawText(w / 2, h * 0.75, Graphics.FONT_SMALL, statusText(), Graphics.TEXT_JUSTIFY_CENTER | Graphics.TEXT_JUSTIFY_VCENTER);
    }

    private function currentHr() as String {
        var info = Activity.getActivityInfo();
        return (info != null && info.currentHeartRate != null) ? info.currentHeartRate.format("%d") : "--";
    }

    private function statusText() as String {
        var l = _logic;
        switch (l.status) {
            case HrStatus.OK: return "OK " + l.low + "-" + l.high;
            case HrStatus.HIGH: return "HIGH +" + l.delta;
            case HrStatus.LOW: return "LOW -" + l.delta;
            case HrStatus.REC: return "REC -" + l.delta;
            case HrStatus.REC_SLOW: return "REC SLOW -" + l.delta;
        }
        return "--";
    }

    private function statusColor(bg as Number) as Number {
        switch (_logic.status) {
            case HrStatus.OK: return Graphics.COLOR_GREEN;
            case HrStatus.HIGH: return Graphics.COLOR_RED;
            case HrStatus.LOW: return Graphics.COLOR_BLUE;
            case HrStatus.REC_SLOW: return Graphics.COLOR_ORANGE;
            case HrStatus.REC: return bg == Graphics.COLOR_BLACK ? Graphics.COLOR_WHITE : Graphics.COLOR_BLACK;
        }
        return Graphics.COLOR_LT_GRAY;
    }
}
