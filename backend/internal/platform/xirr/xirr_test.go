package xirr

import (
	"math"
	"testing"
)

func TestNpv(t *testing.T) {
	given := []CashFlow{
		{
			Value:                   float64(-100),
			YearFromFirstInvestment: float64(0),
		},
		{
			Value:                   float64(-100),
			YearFromFirstInvestment: float64(1),
		},
		{
			Value:                   float64(400),
			YearFromFirstInvestment: float64(2),
		},
	}
	result := npv(given, 0.10)
	expected := 139.669421
	assertFloat(t, expected, result, 1e-6)
}

func TestRate(t *testing.T) {
	tests := []struct {
		name     string
		given    []CashFlow
		expected *float64
	}{
		{
			name: "Happy Path",
			given: []CashFlow{
				{
					Value:                   float64(-100),
					YearFromFirstInvestment: float64(0),
				},
				{
					Value:                   float64(-100),
					YearFromFirstInvestment: float64(1),
				},
				{
					Value:                   float64(400),
					YearFromFirstInvestment: float64(2),
				},
			},
			expected: new(0.5615527784),
		},
		{
			name:     "No Cashflow",
			given:    []CashFlow{},
			expected: nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Rate(tt.given)
			if tt.expected == nil && result != nil {
				t.Errorf("Expected nil but result not nil")
			}
			if tt.expected != nil && result == nil {
				t.Errorf("Expected not nil but result nil")
			}
			if tt.expected != nil && result != nil {
				assertFloat(t, *tt.expected, *result, 1e-6)
			}
		})
	}
}

func assertFloat(t *testing.T, want, got, tol float64) {
	t.Helper() // the failure is reported at the caller's line, not here
	if math.Abs(got-want) > tol {
		t.Errorf("want %.10f, got %.10f (diff %g > tol %g)", want, got, math.Abs(got-want), tol)
	}
}
