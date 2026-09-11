package currency

import "testing"

func TestConvert(t *testing.T) {
	cases := []struct {
		name  string
		cents int
		rate  float64
		want  int
	}{
		{"usd identity", 100, 1, 100},
		{"round down", 100, 0.9231, 92},
		{"round up", 100, 0.9251, 93},
		{"zero", 0, 1.5, 0},
		{"large amount", 12345, 0.9231, 11396}, // 11395.6695 -> 11396
		{"jpy over-scaled by 100", 100, 148.32, 14832},
	}
	for _, c := range cases {
		if got := ConvertAt(c.cents, c.rate); got != c.want {
			t.Errorf("%s: ConvertAt(%d, %v) = %d, want %d", c.name, c.cents, c.rate, got, c.want)
		}
	}
}
