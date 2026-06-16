package service_test

import (
	"testing"
	"time"

	"github.com/example/go-users-api/internal/service"
)

func TestCalculateAge(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name     string
		dob      time.Time
		expected int
	}{
		{
			name:     "birthday already passed this year",
			dob:      time.Date(now.Year()-30, now.Month()-1, now.Day(), 0, 0, 0, 0, time.UTC),
			expected: 30,
		},
		{
			name:     "birthday not yet this year",
			dob:      time.Date(now.Year()-30, now.Month()+1, now.Day(), 0, 0, 0, 0, time.UTC),
			expected: 29,
		},
		{
			name:     "birthday is today",
			dob:      time.Date(now.Year()-25, now.Month(), now.Day(), 0, 0, 0, 0, time.UTC),
			expected: 25,
		},
		{
			name:     "newborn (same day)",
			dob:      time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC),
			expected: 0,
		},
		{
			name:     "classic 1990-05-10 birth date",
			dob:      time.Date(1990, 5, 10, 0, 0, 0, 0, time.UTC),
			expected: calculateExpected(time.Date(1990, 5, 10, 0, 0, 0, 0, time.UTC)),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := service.CalculateAge(tt.dob)
			if got != tt.expected {
				t.Errorf("CalculateAge(%v) = %d; want %d", tt.dob, got, tt.expected)
			}
		})
	}
}

// calculateExpected mirrors the production logic so the test stays independent.
func calculateExpected(dob time.Time) int {
	now := time.Now()
	years := now.Year() - dob.Year()
	if now.Month() < dob.Month() ||
		(now.Month() == dob.Month() && now.Day() < dob.Day()) {
		years--
	}
	return years
}
