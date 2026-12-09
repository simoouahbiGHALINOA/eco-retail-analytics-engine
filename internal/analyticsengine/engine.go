package analyticsengine

import (
	"errors"
	"math"
	"sort"
	"time"
)

var ErrInvalidRetailData = errors.New("invalid retail sales or inventory data")

type Sale struct {
	StoreID        string
	SKU            string
	SoldAt         time.Time
	Units          int64
	UnitPriceCents int64
}

type InventorySnapshot struct {
	StoreID string
	SKU     string
	OnHand  int64
}

type ItemPerformance struct {
	StoreID           string
	SKU               string
	UnitsSold         int64
	RevenueCents      int64
	OnHand            int64
	HasInventory      bool
	AverageDailyUnits float64
	DaysOfSupply      float64
	HasRecentSales    bool
}

type Report struct {
	WindowStart       time.Time
	WindowEnd         time.Time
	TotalUnitsSold    int64
	TotalRevenueCents int64
	Items             []ItemPerformance
}

func AnalyzeRetailSales(sales []Sale, inventory []InventorySnapshot, from, until time.Time) (Report, error) {
	if from.IsZero() || until.IsZero() || !until.After(from) {
		return Report{}, ErrInvalidRetailData
	}

	report := Report{WindowStart: from, WindowEnd: until}
	items := make(map[string]*ItemPerformance)
	getItem := func(storeID, sku string) *ItemPerformance {
		key := storeID + "\x00" + sku
		item := items[key]
		if item == nil {
			item = &ItemPerformance{StoreID: storeID, SKU: sku}
			items[key] = item
		}
		return item
	}

	for _, sale := range sales {
		if sale.StoreID == "" || sale.SKU == "" || sale.SoldAt.IsZero() ||
			sale.Units <= 0 || sale.UnitPriceCents < 0 {
			return Report{}, ErrInvalidRetailData
		}
		if sale.SoldAt.Before(from) || !sale.SoldAt.Before(until) {
			continue
		}
		if sale.UnitPriceCents != 0 && sale.Units > math.MaxInt64/sale.UnitPriceCents {
			return Report{}, ErrInvalidRetailData
		}
		revenue := sale.Units * sale.UnitPriceCents
		item := getItem(sale.StoreID, sale.SKU)
		var ok bool
		item.UnitsSold, ok = addNonnegative(item.UnitsSold, sale.Units)
		if !ok {
			return Report{}, ErrInvalidRetailData
		}
		item.RevenueCents, ok = addNonnegative(item.RevenueCents, revenue)
		if !ok {
			return Report{}, ErrInvalidRetailData
		}
		report.TotalUnitsSold, ok = addNonnegative(report.TotalUnitsSold, sale.Units)
		if !ok {
			return Report{}, ErrInvalidRetailData
		}
		report.TotalRevenueCents, ok = addNonnegative(report.TotalRevenueCents, revenue)
		if !ok {
			return Report{}, ErrInvalidRetailData
		}
	}

	seenInventory := make(map[string]bool)
	for _, snapshot := range inventory {
		key := snapshot.StoreID + "\x00" + snapshot.SKU
		if snapshot.StoreID == "" || snapshot.SKU == "" || snapshot.OnHand < 0 || seenInventory[key] {
			return Report{}, ErrInvalidRetailData
		}
		seenInventory[key] = true
		item := getItem(snapshot.StoreID, snapshot.SKU)
		item.OnHand = snapshot.OnHand
		item.HasInventory = true
	}

	windowDays := until.Sub(from).Hours() / 24
	for _, item := range items {
		if item.UnitsSold > 0 {
			item.HasRecentSales = true
			item.AverageDailyUnits = float64(item.UnitsSold) / windowDays
			if item.HasInventory {
				item.DaysOfSupply = float64(item.OnHand) / item.AverageDailyUnits
			}
		}
		report.Items = append(report.Items, *item)
	}
	sort.Slice(report.Items, func(i, j int) bool {
		if report.Items[i].RevenueCents != report.Items[j].RevenueCents {
			return report.Items[i].RevenueCents > report.Items[j].RevenueCents
		}
		if report.Items[i].UnitsSold != report.Items[j].UnitsSold {
			return report.Items[i].UnitsSold > report.Items[j].UnitsSold
		}
		if report.Items[i].StoreID != report.Items[j].StoreID {
			return report.Items[i].StoreID < report.Items[j].StoreID
		}
		return report.Items[i].SKU < report.Items[j].SKU
	})
	return report, nil
}

func addNonnegative(total, value int64) (int64, bool) {
	if value < 0 || total > math.MaxInt64-value {
		return 0, false
	}
	return total + value, true
}
