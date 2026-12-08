package main

import (
	"fmt"
	"log"

	"github.com/simoouahbiGHALINOA/eco-retail-analytics-engine/internal/analyticsengine"
)

func main() {
	result, err := analyticsengine.Execute([]analyticsengine.Command{
		{ID: "primary", Action: "order", Priority: 5},
		{ID: "secondary", Action: "order", Priority: 2},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Retail commerce: %v\n", result.Accepted)
}
