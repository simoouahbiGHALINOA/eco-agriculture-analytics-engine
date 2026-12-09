package analyticsengine

import (
	"errors"
	"math"
	"reflect"
	"testing"
)

func TestAnalyzeComputesSeasonalYieldInputsAndVariance(t *testing.T) {
	observations := []Observation{
		{Season: "2026-spring", FieldID: "north", AreaSquareMeters: 10000, YieldKilograms: 100, SeedGrams: 2500, FertilizerGrams: 8000, WaterLiters: 1200},
		{Season: "2026-spring", FieldID: "south", AreaSquareMeters: 20000, YieldKilograms: 400, SeedGrams: 5000, FertilizerGrams: 12000, WaterLiters: 2400},
		{Season: "2025-fall", FieldID: "west", AreaSquareMeters: 5000, YieldKilograms: 50, SeedGrams: 1000},
	}
	got, err := Analyze(observations)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Season != "2025-fall" || got[1].Season != "2026-spring" {
		t.Fatalf("seasons are not sorted: %#v", got)
	}
	spring := got[1]
	if spring.FieldCount != 2 || spring.TotalAreaSquareMeters != 30000 || spring.TotalYieldKilograms != 500 || spring.SeedInputGrams != 7500 || spring.FertilizerInputGrams != 20000 || spring.WaterInputLiters != 3600 {
		t.Fatalf("unexpected seasonal totals: %#v", spring)
	}
	if spring.MeanYieldKilogramsPerHectare != 500.0/30000*10000 || spring.YieldVariancePerHectare != 2500 {
		t.Fatalf("unexpected seasonal yield metrics: mean=%v variance=%v", spring.MeanYieldKilogramsPerHectare, spring.YieldVariancePerHectare)
	}
}

func TestAnalyzeIsIndependentOfInputOrder(t *testing.T) {
	first := []Observation{{Season: "summer", FieldID: "b", AreaSquareMeters: 15000, YieldKilograms: 180, SeedGrams: 20}, {Season: "summer", FieldID: "a", AreaSquareMeters: 10000, YieldKilograms: 90, SeedGrams: 10}}
	second := []Observation{first[1], first[0]}
	got1, err := Analyze(first)
	if err != nil {
		t.Fatal(err)
	}
	got2, err := Analyze(second)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got1, got2) {
		t.Fatalf("metrics vary with input order: %#v != %#v", got1, got2)
	}
}

func TestAnalyzeRejectsInvalidDuplicateAndOverflow(t *testing.T) {
	tests := []struct {
		name         string
		observations []Observation
		want         error
	}{
		{"zero area", []Observation{{Season: "spring", FieldID: "x", YieldKilograms: 1}}, ErrInvalidObservation},
		{"duplicate field", []Observation{{Season: "spring", FieldID: "x", AreaSquareMeters: 1}, {Season: "spring", FieldID: "x", AreaSquareMeters: 2}}, ErrDuplicateField},
		{"yield overflow", []Observation{{Season: "spring", FieldID: "x", AreaSquareMeters: 1, YieldKilograms: math.MaxInt64}, {Season: "spring", FieldID: "y", AreaSquareMeters: 1, YieldKilograms: 1}}, ErrMetricOverflow},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := Analyze(test.observations); !errors.Is(err, test.want) {
				t.Fatalf("Analyze() error = %v, want %v", err, test.want)
			}
		})
	}
}

func TestAnalyzeEmptyInputReturnsNoSeasons(t *testing.T) {
	got, err := Analyze(nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("Analyze(nil) = %#v, want no seasons", got)
	}
}
