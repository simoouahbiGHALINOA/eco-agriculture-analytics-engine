package main

import (
	"fmt"
	"log"

	"github.com/simoouahbiGHALINOA/eco-agriculture-analytics-engine/internal/analyticsengine"
)

func main() {
	result, err := analyticsengine.Execute([]analyticsengine.Command{
		{ID: "primary", Action: "observation", Priority: 5},
		{ID: "secondary", Action: "observation", Priority: 2},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Agricultural operations: %v\n", result.Accepted)
}
