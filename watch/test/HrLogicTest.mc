// Unit tests for HrLogic. Run in the simulator:
//   monkeyc -f monkey.jungle -d fr265 -y <developer_key.der> --unit-test -o bin/test.prg
//   connectiq && monkeydo bin/test.prg fr265 -t
import Toybox.Lang;
import Toybox.Test;

// Test helper, kept in a (:test) class so monkeyc does not treat it as a test
// and leaves it out of the release build.
(:test)
class Feed {
    // Feeds the same HR for `secs` seconds starting at t0; returns the next t.
    static function run(l as HrLogic, t0 as Number, secs as Number, hr as Number, kind as Number, lo as Number, hi as Number) as Number {
        for (var t = t0; t < t0 + secs; t++) {
            l.update(t, hr, kind, lo, hi);
        }
        return t0 + secs;
    }
}

(:test)
function testOkInsideTarget(logger as Test.Logger) as Boolean {
    var l = new HrLogic(new HrConfig());
    Feed.run(l, 0, 30, 160, StepKind.ACTIVE, 155, 170);
    Test.assertEqual(l.status, HrStatus.OK);
    return true;
}

(:test)
function testHighAfterHold(logger as Test.Logger) as Boolean {
    var l = new HrLogic(new HrConfig());
    Feed.run(l, 0, 16, 176, StepKind.ACTIVE, 155, 170);
    Test.assertEqual(l.status, HrStatus.HIGH);
    Test.assertEqual(l.delta, 6);
    return true;
}

(:test)
function testNotHighWithinHold(logger as Test.Logger) as Boolean {
    var l = new HrLogic(new HrConfig());
    Feed.run(l, 0, 10, 176, StepKind.ACTIVE, 155, 170);
    Test.assertEqual(l.status, HrStatus.OK);
    return true;
}

(:test)
function testEasyCeilingWithoutWorkoutTarget(logger as Test.Logger) as Boolean {
    var cfg = new HrConfig();
    cfg.easyCeiling = 148;
    var l = new HrLogic(cfg);
    Feed.run(l, 0, 20, 155, StepKind.ACTIVE, 0, 0);
    Test.assertEqual(l.status, HrStatus.HIGH);
    Test.assertEqual(l.high, 148);
    return true;
}

(:test)
function testLowOnlyInMainWork(logger as Test.Logger) as Boolean {
    var l = new HrLogic(new HrConfig());
    Feed.run(l, 0, 20, 140, StepKind.ACTIVE, 155, 170);
    Test.assertEqual(l.status, HrStatus.LOW);
    var w = new HrLogic(new HrConfig());
    Feed.run(w, 0, 20, 100, StepKind.OTHER, 0, 0);   // warmup below floor: no LOW
    Test.assertEqual(w.status, HrStatus.OK);
    return true;
}

// Rep 2 of the 2 Dec run: HR 166 at the end, recovery never below 162.
(:test)
function testRecSlowWhenHrStaysUp(logger as Test.Logger) as Boolean {
    var l = new HrLogic(new HrConfig());
    var t = Feed.run(l, 0, 60, 166, StepKind.ACTIVE, 155, 170);
    t = Feed.run(l, t, 30, 164, StepKind.RECOVERY, 0, 0);
    Test.assertEqual(l.status, HrStatus.REC);      // still inside the 60 s window
    Feed.run(l, t, 31, 162, StepKind.RECOVERY, 0, 0);
    Test.assertEqual(l.status, HrStatus.REC_SLOW);
    Test.assertEqual(l.delta, 4);
    return true;
}

// Rep 1 of the 2 Dec run: HR drops to 136 then climbs back: minimum counts.
(:test)
function testRecUsesMinimumHr(logger as Test.Logger) as Boolean {
    var l = new HrLogic(new HrConfig());
    var t = Feed.run(l, 0, 60, 166, StepKind.ACTIVE, 155, 170);
    t = Feed.run(l, t, 40, 136, StepKind.RECOVERY, 0, 0);
    Feed.run(l, t, 40, 157, StepKind.RECOVERY, 0, 0);
    Test.assertEqual(l.status, HrStatus.REC);
    Test.assertEqual(l.delta, 30);
    return true;
}

(:test)
function testNoHrSignal(logger as Test.Logger) as Boolean {
    var l = new HrLogic(new HrConfig());
    Feed.run(l, 0, 20, 0, StepKind.ACTIVE, 155, 170);
    Test.assertEqual(l.status, HrStatus.NO_HR);
    return true;
}

(:test)
function testChangedFiresOnceForVibrate(logger as Test.Logger) as Boolean {
    var l = new HrLogic(new HrConfig());
    Feed.run(l, 0, 15, 176, StepKind.ACTIVE, 155, 170);
    Test.assert(!l.changed);
    l.update(15, 176, StepKind.ACTIVE, 155, 170);
    Test.assert(l.changed);           // just became HIGH
    l.update(16, 176, StepKind.ACTIVE, 155, 170);
    Test.assert(!l.changed);          // still HIGH: no second vibration
    return true;
}
