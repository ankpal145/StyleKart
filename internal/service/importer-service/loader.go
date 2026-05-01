package importer

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/stylekart/inventory-system/pkg/models"
)

func openCSV(path string) (*csv.Reader, *os.File, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, nil, fmt.Errorf("open %s: %w", path, err)
	}
	r := csv.NewReader(f)
	r.TrimLeadingSpace = true
	r.LazyQuotes = true
	return r, f, nil
}

func headerIndex(headers []string) map[string]int {
	idx := make(map[string]int, len(headers))
	for i, h := range headers {
		idx[strings.TrimSpace(strings.ToLower(h))] = i
	}
	return idx
}

func col(row []string, idx map[string]int, key string) string {
	i, ok := idx[key]
	if !ok || i >= len(row) {
		return ""
	}
	return strings.TrimSpace(row[i])
}

func colFloat(row []string, idx map[string]int, key string) float64 {
	v, _ := strconv.ParseFloat(col(row, idx, key), 64)
	return v
}

func colInt(row []string, idx map[string]int, key string) int {
	v, _ := strconv.Atoi(col(row, idx, key))
	return v
}

func colTime(row []string, idx map[string]int, key string) time.Time {
	raw := col(row, idx, key)
	if raw == "" {
		return time.Time{}
	}
	for _, layout := range []string{
		"2006-01-02",
		"02-01-2006",
		"2006-01-02T15:04:05Z",
		"2006-01-02 15:04:05",
		"Jan 2, 2006",
	} {
		if t, err := time.Parse(layout, raw); err == nil {
			return t
		}
	}
	return time.Time{}
}

// LoadProducts reads Product_Master CSV.
func LoadProducts(path string) ([]models.Product, error) {
	r, f, err := openCSV(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	headers, err := r.Read()
	if err != nil {
		return nil, fmt.Errorf("read header: %w", err)
	}
	idx := headerIndex(headers)

	var products []models.Product
	for {
		row, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read row: %w", err)
		}
		products = append(products, models.Product{
			SKCode:       col(row, idx, "sk_code"),
			Name:         col(row, idx, "name"),
			Category:     col(row, idx, "category"),
			Fabric:       col(row, idx, "fabric"),
			Color:        col(row, idx, "color"),
			Size:         col(row, idx, "size"),
			MRP:          colFloat(row, idx, "mrp"),
			SellingPrice: colFloat(row, idx, "selling_price"),
			CostPrice:    colFloat(row, idx, "cost_price"),
			Status:       col(row, idx, "status"),
			Description:  col(row, idx, "description"),
			HSN:          col(row, idx, "hsn"),
			Weight:       colFloat(row, idx, "weight"),
		})
	}
	return products, nil
}

// LoadMappings reads SKU_Mapping CSV.
func LoadMappings(path string) ([]models.SKUMapping, error) {
	r, f, err := openCSV(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	headers, err := r.Read()
	if err != nil {
		return nil, fmt.Errorf("read header: %w", err)
	}
	idx := headerIndex(headers)

	var mappings []models.SKUMapping
	for {
		row, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read row: %w", err)
		}

		skCode := col(row, idx, "sk_code")
		whCode := col(row, idx, "wh_code")
		mynCode := col(row, idx, "myntra_code")
		ajCode := col(row, idx, "ajio_code")

		status := models.MappingStatusUnmapped
		filled := 0
		if whCode != "" {
			filled++
		}
		if mynCode != "" {
			filled++
		}
		if ajCode != "" {
			filled++
		}
		switch {
		case filled == 3:
			status = models.MappingStatusMapped
		case filled > 0:
			status = models.MappingStatusPartial
		}

		mappings = append(mappings, models.SKUMapping{
			SKCode:      skCode,
			WHCode:      whCode,
			MyntraCode:  mynCode,
			AjioCode:    ajCode,
			Status:      status,
			LastUpdated: colTime(row, idx, "last_updated"),
		})
	}
	return mappings, nil
}

// LoadInventory reads Inventory_Live CSV.
func LoadInventory(path string) ([]models.InventorySnapshot, error) {
	r, f, err := openCSV(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	headers, err := r.Read()
	if err != nil {
		return nil, fmt.Errorf("read header: %w", err)
	}
	idx := headerIndex(headers)

	var snapshots []models.InventorySnapshot
	for {
		row, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read row: %w", err)
		}

		syncTime := colTime(row, idx, "last_sync")
		if syncTime.IsZero() {
			syncTime = time.Now()
		}

		shopQty := colInt(row, idx, "shopify_qty")
		mynQty := colInt(row, idx, "myntra_qty")
		ajQty := colInt(row, idx, "ajio_qty")

		channels := []models.ChannelStock{
			{Channel: models.ChannelShopify, Quantity: shopQty, LastSync: syncTime},
			{Channel: models.ChannelMyntra, Quantity: mynQty, LastSync: syncTime},
			{Channel: models.ChannelAjio, Quantity: ajQty, LastSync: syncTime},
		}

		totalListed := colInt(row, idx, "total_listed")
		if totalListed == 0 {
			totalListed = shopQty + mynQty + ajQty
		}

		snapshots = append(snapshots, models.InventorySnapshot{
			SKCode:        col(row, idx, "sk_code"),
			WarehouseQty:  colInt(row, idx, "warehouse_qty"),
			ChannelStocks: channels,
			TotalListed:   totalListed,
			Notes:         col(row, idx, "notes"),
			SnapshotTime:  syncTime,
		})
	}
	return snapshots, nil
}

// LoadReturns reads Returns_Feb CSV.
func LoadReturns(path string) ([]models.ReturnRecord, error) {
	r, f, err := openCSV(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	headers, err := r.Read()
	if err != nil {
		return nil, fmt.Errorf("read header: %w", err)
	}
	idx := headerIndex(headers)

	var returns []models.ReturnRecord
	for {
		row, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read row: %w", err)
		}

		plat := strings.ToLower(col(row, idx, "platform"))
		var ch models.Channel
		switch {
		case strings.Contains(plat, "myntra"):
			ch = models.ChannelMyntra
		case strings.Contains(plat, "ajio"):
			ch = models.ChannelAjio
		default:
			ch = models.ChannelShopify
		}

		returns = append(returns, models.ReturnRecord{
			OrderID:      col(row, idx, "order_id"),
			SKCode:       col(row, idx, "sk_code"),
			Platform:     ch,
			ReturnReason: col(row, idx, "return_reason"),
			Condition:    col(row, idx, "condition"),
			RefundAmount: colFloat(row, idx, "refund_amount"),
			ReturnDate:   colTime(row, idx, "return_date"),
		})
	}
	return returns, nil
}
