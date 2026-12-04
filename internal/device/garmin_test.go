package device

import "testing"

func TestIsGarmin(t *testing.T) {
	cases := []struct {
		maker, label string
		want         bool
	}{
		{"Garmin", "Forerunner 265", true},
		{"", "Forerunner 265", true},
		{"GARMIN International", "", true},
		{"Samsung", "Galaxy S24", false},
		{"", "", false},
	}
	for _, c := range cases {
		if got := isGarmin(c.maker, c.label); got != c.want {
			t.Errorf("isGarmin(%q, %q) = %v", c.maker, c.label, got)
		}
	}
}
