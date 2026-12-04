import Toybox.Application;
import Toybox.Lang;
import Toybox.WatchUi;

class FitdockApp extends Application.AppBase {
    private var _field as FitdockField or Null = null;

    function initialize() {
        AppBase.initialize();
    }

    function getInitialView() as [WatchUi.Views] or [WatchUi.Views, WatchUi.InputDelegates] {
        _field = new FitdockField();
        return [_field as FitdockField];
    }

    // Settings changed in the Garmin Connect app.
    function onSettingsChanged() as Void {
        if (_field != null) {
            (_field as FitdockField).loadSettings();
        }
        WatchUi.requestUpdate();
    }
}
