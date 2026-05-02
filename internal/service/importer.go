package service

import (
	"encoding/csv"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/stylekart/inventory-system/pkg/models"
)

type Importer interface {
	LoadProducts(path string) ([]models.Product, error)
	LoadMappings(path string) ([]models.SKUMapping, error)
	LoadInventory(path string) ([]models.InventorySnapshot, error)
	LoadReturns(path string) ([]models.ChannelReturn, error)
}

type csvImporter struct {
	logger *slog.Logger
}

func NewImporter(logger *slog.Logger) Importer {
	return &csvImporter{logger: logger.With("service", "importer")}
}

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
	return buildColumnIndex(headers)
}

// buildColumnIndex turns CSV headings into snake_case keys (drops parenthetical suffixes such as "(Rs)") and
// adds aliases so layouts like product_master.csv and inventory_live.csv map to the importer's canonical keys.
func buildColumnIndex(headers []string) map[string]int {
	idx := make(map[string]int, len(headers)*2)
	register := func(key string, i int) {
		if key != "" {
			idx[key] = i
		}
	}

	for i, raw := range headers {
		canons := headerCanonicalKeys(strings.TrimSpace(raw))
		for _, k := range canons {
			register(k, i)
		}
	}

	aliasPairs := [][]string{
		{"product_name", "name"},
		{"hsn_code", "hsn"},
		{"weight_g", "weight"},
		{"last_sync_date", "last_sync"},
		{"shopify_count", "shopify_qty"},
		{"myntra_count", "myntra_qty"},
		{"ajio_count", "ajio_qty"},
		{"warehouse", "warehouse_qty"},
	}

	for _, pair := range aliasPairs {
		if j, ok := idx[pair[0]]; ok {
			idx[pair[1]] = j
		}
	}
	return idx
}

// headerCanonicalKeys prefers a label without trailing "(...)" qualifiers, snake_cased — e.g. "MRP (Rs)" → mrp,
// "SK_Code (Internal)" → sk_code.
func headerCanonicalKeys(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	noParen := raw
	for {
		lp := strings.Index(noParen, "(")
		if lp < 0 {
			break
		}
		noParen = strings.TrimSpace(noParen[:lp])
		if noParen == "" {
			return nil
		}
	}
	snake := strings.ToLower(strings.TrimSpace(noParen))
	snake = strings.ReplaceAll(snake, " ", "_")

	var keys []string
	add := func(s string) {
		if s == "" {
			return
		}
		for _, existing := range keys {
			if existing == s {
				return
			}
		}
		keys = append(keys, s)
	}

	add(snake)
	legacy := strings.TrimSpace(strings.ToLower(strings.ReplaceAll(raw, " ", "_")))
	if legacy != snake {
		add(legacy)
	}
	return keys
}

func deriveMappingStatus(csvStatus string, whCode, mynCode, ajCode string) models.MappingStatus {
	if st, ok := models.NormalizeMappingStatusFromCSV(csvStatus); ok {
		return st
	}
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
	switch filled {
	case 3:
		return models.MappingStatusMapped
	case 0:
		return models.MappingStatusUnmapped
	default:
		return models.MappingStatusPartial
	}
}

func inferReturnChannel(platformRaw string) models.Channel {
	switch strings.ToLower(strings.TrimSpace(platformRaw)) {
	case "myntra":
		return models.ChannelMyntra
	case "shopify":
		return models.ChannelShopify
	case "ajio":
		return models.ChannelAjio
	default:
		return ""
	}
}

func col(row []string, idx map[string]int, key string) string {
	i, ok := idx[key]
	if !ok || i >= len(row) {
		return ""
	}
	return strings.TrimSpace(row[i])
}

func (s *csvImporter) colFloat(row []string, idx map[string]int, key string, rowNum int) float64 {
	raw := col(row, idx, key)
	if raw == "" {
		return 0
	}
	v, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		s.logger.Warn("failed to parse float", "column", key, "value", raw, "row", rowNum, "error", err)
		return 0
	}
	return v
}

func (s *csvImporter) colInt(row []string, idx map[string]int, key string, rowNum int) int {
	raw := col(row, idx, key)
	if raw == "" {
		return 0
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		s.logger.Warn("failed to parse int", "column", key, "value", raw, "row", rowNum, "error", err)
		return 0
	}
	return v
}

func colTime(raw string) time.Time {
	if raw == "" {
		return time.Time{}
	}
	for _, layout := range []string{"2006-01-02", "02-01-2006", "2006-01-02T15:04:05Z", "2006-01-02 15:04:05", "Jan 2, 2006"} {
		if t, err := time.Parse(layout, raw); err == nil {
			return t
		}
	}
	return time.Time{}
}

func (s *csvImporter) LoadProducts(path string) ([]models.Product, error) {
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
	rowNum := 1
	for {
		row, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read row %d: %w", rowNum, err)
		}
		rowNum++
		sk := strings.TrimSpace(col(row, idx, "sk_code"))
		if sk == "" {
			continue
		}
		products = append(products, models.Product{
			SKCode: col(row, idx, "sk_code"), Name: col(row, idx, "name"),
			Category: col(row, idx, "category"), Fabric: col(row, idx, "fabric"),
			Color: col(row, idx, "color"), Size: col(row, idx, "size"),
			MRP: s.colFloat(row, idx, "mrp", rowNum), SellingPrice: s.colFloat(row, idx, "selling_price", rowNum),
			CostPrice: s.colFloat(row, idx, "cost_price", rowNum), Status: col(row, idx, "status"),
			Description: col(row, idx, "description"), HSN: col(row, idx, "hsn"),
			Weight: s.colFloat(row, idx, "weight", rowNum),
		})
	}
	s.logger.Info("loaded products", "count", len(products), "path", path)
	return products, nil
}

func (s *csvImporter) LoadMappings(path string) ([]models.SKUMapping, error) {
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
	rowNum := 1
	for {
		row, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read row %d: %w", rowNum, err)
		}
		rowNum++
		skCode := strings.TrimSpace(col(row, idx, "sk_code"))
		if skCode == "" {
			continue
		}
		whCode := col(row, idx, "wh_code")
		mynCode := col(row, idx, "myntra_code")
		ajCode := col(row, idx, "ajio_code")
		statusStr := col(row, idx, "status")
		status := deriveMappingStatus(statusStr, whCode, mynCode, ajCode)

		mappings = append(mappings, models.SKUMapping{
			SKCode: skCode, WHCode: whCode, MyntraCode: mynCode, AjioCode: ajCode,
			Status: status, LastUpdated: colTime(col(row, idx, "last_updated")),
		})
	}
	s.logger.Info("loaded mappings", "count", len(mappings), "path", path)
	return mappings, nil
}

func (s *csvImporter) LoadInventory(path string) ([]models.InventorySnapshot, error) {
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
	rowNum := 1
	for {
		row, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read row %d: %w", rowNum, err)
		}
		rowNum++
		sk := strings.TrimSpace(col(row, idx, "sk_code"))
		if sk == "" {
			continue
		}
		syncTime := colTime(col(row, idx, "last_sync"))
		if syncTime.IsZero() {
			syncTime = time.Now()
		}
		shopQty := s.colInt(row, idx, "shopify_qty", rowNum)
		mynQty := s.colInt(row, idx, "myntra_qty", rowNum)
		ajQty := s.colInt(row, idx, "ajio_qty", rowNum)
		channels := []models.ChannelStock{
			{Channel: models.ChannelShopify, Quantity: shopQty, LastSync: syncTime},
			{Channel: models.ChannelMyntra, Quantity: mynQty, LastSync: syncTime},
			{Channel: models.ChannelAjio, Quantity: ajQty, LastSync: syncTime},
		}
		totalListed := s.colInt(row, idx, "total_listed", rowNum)
		if totalListed == 0 {
			totalListed = shopQty + mynQty + ajQty
		}
		snapshots = append(snapshots, models.InventorySnapshot{
			SKCode: sk, WarehouseQty: s.colInt(row, idx, "warehouse_qty", rowNum),
			ChannelStocks: channels, TotalListed: totalListed,
			Notes: col(row, idx, "notes"), SnapshotTime: syncTime,
		})
	}
	s.logger.Info("loaded inventory", "count", len(snapshots), "path", path)
	return snapshots, nil
}

func (s *csvImporter) LoadReturns(path string) ([]models.ChannelReturn, error) {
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
	var out []models.ChannelReturn
	rowNum := 1
	for {
		row, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read row %d: %w", rowNum, err)
		}
		rowNum++
		pr := strings.TrimSpace(col(row, idx, "platform"))
		sk := strings.TrimSpace(col(row, idx, "sk_code"))
		out = append(out, models.ChannelReturn{
			OrderID:     col(row, idx, "order_id"),
			PlatformRaw: pr,
			Platform:    inferReturnChannel(pr),
			SKCode:      sk,
			ProductName: col(row, idx, "product_name"),
			ReturnDate:  colTime(col(row, idx, "return_date")),
		})
	}
	s.logger.Info("loaded returns", "count", len(out), "path", path)
	return out, nil
}
