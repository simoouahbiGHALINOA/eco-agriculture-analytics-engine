package analyticsengine

import (
	"errors"
	"fmt"
	"math"
	"sort"
)

var (
	ErrInvalidObservation = errors.New("invalid field observation")
	ErrDuplicateField     = errors.New("duplicate field in season")
	ErrMetricOverflow     = errors.New("season total overflows int64")
)

type Observation struct {
	Season           string
	FieldID          string
	AreaSquareMeters int64
	YieldKilograms   int64
	SeedGrams        int64
	FertilizerGrams  int64
	WaterLiters      int64
}

type SeasonMetrics struct {
	Season                       string
	FieldCount                   int
	TotalAreaSquareMeters        int64
	TotalYieldKilograms          int64
	SeedInputGrams               int64
	FertilizerInputGrams         int64
	WaterInputLiters             int64
	MeanYieldKilogramsPerHectare float64
	YieldVariancePerHectare      float64
}

// Analyze groups field observations by season and reports yield, input, and variance metrics.
func Analyze(observations []Observation) ([]SeasonMetrics, error) {
	bySeason := make(map[string][]Observation)
	seenFields := make(map[[2]string]struct{}, len(observations))
	for _, observation := range observations {
		if observation.Season == "" || observation.FieldID == "" || observation.AreaSquareMeters <= 0 || observation.YieldKilograms < 0 || observation.SeedGrams < 0 || observation.FertilizerGrams < 0 || observation.WaterLiters < 0 {
			return nil, fmt.Errorf("%w: season %q field %q has invalid identifiers, area, yield, or inputs", ErrInvalidObservation, observation.Season, observation.FieldID)
		}
		key := [2]string{observation.Season, observation.FieldID}
		if _, exists := seenFields[key]; exists {
			return nil, fmt.Errorf("%w: season %q field %q", ErrDuplicateField, observation.Season, observation.FieldID)
		}
		seenFields[key] = struct{}{}
		bySeason[observation.Season] = append(bySeason[observation.Season], observation)
	}

	seasons := make([]string, 0, len(bySeason))
	for season := range bySeason {
		seasons = append(seasons, season)
	}
	sort.Strings(seasons)
	results := make([]SeasonMetrics, 0, len(seasons))
	for _, season := range seasons {
		fields := bySeason[season]
		sort.Slice(fields, func(i, j int) bool { return fields[i].FieldID < fields[j].FieldID })
		metrics := SeasonMetrics{Season: season, FieldCount: len(fields)}
		var meanYield, sumSquaredDeviation float64
		for index, field := range fields {
			var err error
			if metrics.TotalAreaSquareMeters, err = add(metrics.TotalAreaSquareMeters, field.AreaSquareMeters); err != nil {
				return nil, err
			}
			if metrics.TotalYieldKilograms, err = add(metrics.TotalYieldKilograms, field.YieldKilograms); err != nil {
				return nil, err
			}
			if metrics.SeedInputGrams, err = add(metrics.SeedInputGrams, field.SeedGrams); err != nil {
				return nil, err
			}
			if metrics.FertilizerInputGrams, err = add(metrics.FertilizerInputGrams, field.FertilizerGrams); err != nil {
				return nil, err
			}
			if metrics.WaterInputLiters, err = add(metrics.WaterInputLiters, field.WaterLiters); err != nil {
				return nil, err
			}

			yieldPerHectare := float64(field.YieldKilograms) / float64(field.AreaSquareMeters) * 10000
			delta := yieldPerHectare - meanYield
			meanYield += delta / float64(index+1)
			sumSquaredDeviation += delta * (yieldPerHectare - meanYield)
		}
		metrics.MeanYieldKilogramsPerHectare = float64(metrics.TotalYieldKilograms) / float64(metrics.TotalAreaSquareMeters) * 10000
		metrics.YieldVariancePerHectare = sumSquaredDeviation / float64(metrics.FieldCount)
		results = append(results, metrics)
	}
	return results, nil
}

func add(total, value int64) (int64, error) {
	if value > math.MaxInt64-total {
		return 0, ErrMetricOverflow
	}
	return total + value, nil
}
