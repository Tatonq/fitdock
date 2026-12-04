package device

import "strings"

// isGarmin decides whether a portable device is a Garmin watch from the
// manufacturer and friendly name Windows reports.
func isGarmin(manufacturer, label string) bool {
	return strings.Contains(strings.ToLower(manufacturer), "garmin") ||
		strings.Contains(strings.ToLower(label), "garmin") ||
		strings.Contains(strings.ToLower(label), "forerunner")
}
