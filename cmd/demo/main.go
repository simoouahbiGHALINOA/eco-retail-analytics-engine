package main

import (
	"fmt"
	"log"
	"time"

	"github.com/simoouahbiGHALINOA/eco-retail-analytics-engine/internal/analyticsengine"
)

func main() {
	from := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	until := from.Add(7 * 24 * time.Hour)
	report, err := analyticsengine.AnalyzeRetailSales(
		[]analyticsengine.Sale{
			{StoreID: "store-01", SKU: "COFFEE-12", SoldAt: from.Add(12 * time.Hour), Units: 24, UnitPriceCents: 749},
			{StoreID: "store-01", SKU: "COFFEE-12", SoldAt: from.Add(3 * 24 * time.Hour), Units: 18, UnitPriceCents: 749},
			{StoreID: "store-02", SKU: "TEA-08", SoldAt: from.Add(2 * 24 * time.Hour), Units: 10, UnitPriceCents: 525},
		},
		[]analyticsengine.InventorySnapshot{
			{StoreID: "store-01", SKU: "COFFEE-12", OnHand: 84},
			{StoreID: "store-02", SKU: "TEA-08", OnHand: 16},
			{StoreID: "store-02", SKU: "MUG-03", OnHand: 22},
		},
		from,
		until,
	)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Retail sales and inventory report (%s through %s, synthetic data)\n",
		report.WindowStart.Format("2006-01-02"), report.WindowEnd.Format("2006-01-02"))
	fmt.Printf("Total units: %d | total revenue: $%.2f\n",
		report.TotalUnitsSold, float64(report.TotalRevenueCents)/100)
	for _, item := range report.Items {
		fmt.Printf("- store=%s sku=%s units=%d revenue=$%.2f on_hand=%d days_supply=%.1f has_recent_sales=%t\n",
			item.StoreID, item.SKU, item.UnitsSold, float64(item.RevenueCents)/100,
			item.OnHand, item.DaysOfSupply, item.HasRecentSales)
	}
}
