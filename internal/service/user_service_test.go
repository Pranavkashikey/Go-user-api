package service

import (
	"testing"
	"time"
)

func TestCalculateAge(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name string
		dob  time.Time
		want int
	}{
		{
			name: "birthday already passed this year",
			dob:  time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC),
			want: now.Year() - 1990,
		},
		{
			name: "birthday is today",
			dob:  time.Date(2000, now.Month(), now.Day(), 0, 0, 0, 0, time.UTC),
			want: now.Year() - 2000,
		},
		{
			name: "birthday not yet reached this year",
			// Always in the future within this year.
			dob:  time.Date(1985, 12, 31, 0, 0, 0, 0, time.UTC),
			want: calculateExpectedAge(time.Date(1985, 12, 31, 0, 0, 0, 0, time.UTC)),
		},
		{
			name: "newborn (age 0)",
			dob:  now,
			want: 0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := CalculateAge(tc.dob)
			if got != tc.want {
				t.Errorf("CalculateAge(%v) = %d, want %d", tc.dob, got, tc.want)
			}
		})
	}
}

// calculateExpectedAge mirrors the production logic for test expectations.
func calculateExpectedAge(dob time.Time) int {
	now := time.Now()
	years := now.Year() - dob.Year()
	if now.YearDay() < dob.YearDay() {
		years--
	}
	return years
}
