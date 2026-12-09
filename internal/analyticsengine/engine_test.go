package analyticsengine

import (
	"errors"
	"math"
	"testing"
	"time"
)

func TestAnalyzeRetailSalesAggregatesWindowAndInventory(t *testing.T) {
	from := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	until := from.Add(2 * 24 * time.Hour)
	report, err := AnalyzeRetailSales(
		[]Sale{
			{StoreID: "north", SKU: "A-1", SoldAt: from, Units: 3, UnitPriceCents: 500},
			{StoreID: "north", SKU: "A-1", SoldAt: from.Add(24 * time.Hour), Units: 2, UnitPriceCents: 550},
			{StoreID: "south", SKU: "B-2", SoldAt: from.Add(-time.Hour), Units: 8, UnitPriceCents: 100},
			{StoreID: "south", SKU: "C-3", SoldAt: until, Units: 5, UnitPriceCents: 300},
		},
		[]InventorySnapshot{
			{StoreID: "north", SKU: "A-1", OnHand: 10},
			{StoreID: "north", SKU: "D-4", OnHand: 7},
		},
		from,
		until,
	)
	if err != nil {
		t.Fatal(err)
	}
	if report.TotalUnitsSold != 5 || report.TotalRevenueCents != 2600 {
		t.Fatalf("totals = units %d, revenue %d; want 5 and 2600", report.TotalUnitsSold, report.TotalRevenueCents)
	}
	if len(report.Items) != 2 || report.Items[0].SKU != "A-1" || report.Items[1].SKU != "D-4" {
		t.Fatalf("unexpected item ranking: %#v", report.Items)
	}
	sold := report.Items[0]
	if sold.UnitsSold != 5 || sold.RevenueCents != 2600 || !sold.HasInventory ||
		math.Abs(sold.AverageDailyUnits-2.5) > 1e-9 || math.Abs(sold.DaysOfSupply-4) > 1e-9 {
		t.Fatalf("unexpected sales/inventory metrics: %#v", sold)
	}
	if report.Items[1].HasRecentSales || report.Items[1].DaysOfSupply != 0 {
		t.Fatalf("stock-only item should not invent demand: %#v", report.Items[1])
	}
}

func TestAnalyzeRetailSalesRejectsInvalidWindowDuplicatesAndOverflow(t *testing.T) {
	from := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	until := from.Add(24 * time.Hour)
	_, err := AnalyzeRetailSales(nil, nil, until, from)
	if !errors.Is(err, ErrInvalidRetailData) {
		t.Fatalf("invalid-window error = %v, want invalid retail data", err)
	}
	_, err = AnalyzeRetailSales(nil, []InventorySnapshot{
		{StoreID: "north", SKU: "A-1", OnHand: 1},
		{StoreID: "north", SKU: "A-1", OnHand: 2},
	}, from, until)
	if !errors.Is(err, ErrInvalidRetailData) {
		t.Fatalf("duplicate-inventory error = %v, want invalid retail data", err)
	}
	_, err = AnalyzeRetailSales([]Sale{{
		StoreID: "north", SKU: "A-1", SoldAt: from, Units: math.MaxInt64, UnitPriceCents: 2,
	}}, nil, from, until)
	if !errors.Is(err, ErrInvalidRetailData) {
		t.Fatalf("overflow error = %v, want invalid retail data", err)
	}
}
