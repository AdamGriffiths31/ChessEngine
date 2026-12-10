package bench

import "testing"

func TestCalculateSTSRatingMatchesHistory(t *testing.T) {
	t.Parallel()

	// Percents are the raw score/max*100 values behind tools/results/sts_history.md.
	// The displayed percent in that file is rounded; the rating truncates first.
	tests := []struct {
		percent float64
		rating  int
	}{
		{36, 2028},
		{45.333, 2036},
		{50, 2400},
		{65.666, 2715},
		{68.166, 2724},
		{69.666, 2727},
		{70.5, 3000},
		{79, 3018},
		{85, 3210},
		{90, 3400},
		{95, 3410},
	}

	for _, tc := range tests {
		if got := CalculateSTSRating(tc.percent); got != tc.rating {
			t.Errorf("CalculateSTSRating(%v) = %d, want %d", tc.percent, got, tc.rating)
		}
	}
}
