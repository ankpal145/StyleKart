package importer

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

type importerServiceImpl struct {
	logger *slog.Logger
}

func NewImporterService(logger *slog.Logger) ImporterService {
	return &importerServiceImpl{logger: logger.With("service", "importer")}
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

func (s *importerServiceImpl) colFloat(row []string, idx map[string]int, key string, rowNum int) float64 {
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

func (s *importerServiceImpl) colInt(row []string, idx map[string]int, key string, rowNum int) int {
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

func (s *importerServiceImpl) LoadProducts(path string) ([]models.Product, error) {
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

func (s *importerServiceImpl) LoadMappings(path string) ([]models.SKUMapping, error) {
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
		skCode := col(row, idx, "sk_code")
		whCode := col(row, idx, "wh_code")
		mynCode := col(row, idx, "myntra_code")
		ajCode := col(row, idx, "ajio_code")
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
		status := models.MappingStatusUnmapped
		if filled == 3 {
			status = models.MappingStatusMapped
		} else if filled > 0 {
			status = models.MappingStatusPartial
		}
		mappings = append(mappings, models.SKUMapping{
			SKCode: skCode, WHCode: whCode, MyntraCode: mynCode, AjioCode: ajCode,
			Status: status, LastUpdated: colTime(col(row, idx, "last_updated")),
		})
	}
	s.logger.Info("loaded mappings", "count", len(mappings), "path", path)
	return mappings, nil
}

func (s *importerServiceImpl) LoadInventory(path string) ([]models.InventorySnapshot, error) {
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
			SKCode: col(row, idx, "sk_code"), WarehouseQty: s.colInt(row, idx, "warehouse_qty", rowNum),
			ChannelStocks: channels, TotalListed: totalListed,
			Notes: col(row, idx, "notes"), SnapshotTime: syncTime,
		})
	}
	s.logger.Info("loaded inventory", "count", len(snapshots), "path", path)
	return snapshots, nil
}
