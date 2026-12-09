package main

import (
	"fmt"
	"log"

	"github.com/simoouahbiGHALINOA/eco-agriculture-analytics-engine/internal/analyticsengine"
)

func main() {
	seasons, err := analyticsengine.Analyze([]analyticsengine.Observation{
		{Season: "2026-spring", FieldID: "north", AreaSquareMeters: 10000, YieldKilograms: 1200, SeedGrams: 20000, FertilizerGrams: 45000, WaterLiters: 9000},
		{Season: "2026-spring", FieldID: "south", AreaSquareMeters: 15000, YieldKilograms: 2100, SeedGrams: 30000, FertilizerGrams: 60000, WaterLiters: 12500},
		{Season: "2026-fall", FieldID: "east", AreaSquareMeters: 8000, YieldKilograms: 960, SeedGrams: 12000, FertilizerGrams: 25000, WaterLiters: 7200},
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, season := range seasons {
		fmt.Printf("%s | fields: %d | yield: %.1f kg/ha | variance: %.1f | fertilizer: %d g | water: %d L\n",
			season.Season, season.FieldCount, season.MeanYieldKilogramsPerHectare, season.YieldVariancePerHectare, season.FertilizerInputGrams, season.WaterInputLiters)
	}
}
