package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/stylekart/inventory-system/internal/repo"
	"github.com/stylekart/inventory-system/pkg/models"
)

type ReconciliationService interface {
	Run(ctx context.Context) (models.ReconciliationReport, error)
	BuildUnifiedView(ctx context.Context) ([]models.UnifiedInventoryView, error)
	AnalyzeReturns(ctx context.Context) (*models.ReturnsInsights, error)
}

type ReconcilerConfig struct {
	StaleSyncThreshold  time.Duration
	CriticalOversellQty int
}

func (cfg ReconcilerConfig) StaleSyncDays() int {
	return int(cfg.StaleSyncThreshold.Hours() / 24)
}

func DaysToThreshold(days int) time.Duration {
	return time.Duration(days) * 24 * time.Hour
}

type reconciliationServiceImpl struct {
	products  repo.ProductRepo
	mappings  repo.MappingRepo
	inventory repo.InventoryRepo
	issues    repo.IssueRepo
	returns   repo.ReturnRepo
	mapper    MappingService
	validator ValidationService
	logger    *slog.Logger
	cfg       ReconcilerConfig
	seq       int
}

func NewReconciliationService(
	products repo.ProductRepo,
	mappings repo.MappingRepo,
	inventory repo.InventoryRepo,
	issues repo.IssueRepo,
	returnRows repo.ReturnRepo,
	mapper MappingService,
	validator ValidationService,
	logger *slog.Logger,
	cfg ReconcilerConfig,
) ReconciliationService {
	return &reconciliationServiceImpl{
		products: products, mappings: mappings, inventory: inventory,
		issues: issues, returns: returnRows, mapper: mapper, validator: validator,
		logger: logger.With("service", "reconciler"), cfg: cfg,
	}
}

func (r *reconciliationServiceImpl) nextID() string {
	r.seq++
	return fmt.Sprintf("ISS-%04d", r.seq)
}

func (r *reconciliationServiceImpl) Run(ctx context.Context) (models.ReconciliationReport, error) {
	if err := r.issues.Clear(ctx); err != nil {
		return models.ReconciliationReport{}, fmt.Errorf("clear issues: %w", err)
	}
	r.seq = 0
	now := time.Now()

	allProducts, err := r.products.All(ctx)
	if err != nil {
		return models.ReconciliationReport{}, fmt.Errorf("fetch products: %w", err)
	}
	allSnapshots, err := r.inventory.All(ctx)
	if err != nil {
		return models.ReconciliationReport{}, fmt.Errorf("fetch inventory: %w", err)
	}

	snapshotMap := make(map[string]models.InventorySnapshot, len(allSnapshots))
	for _, s := range allSnapshots {
		snapshotMap[s.SKCode] = s
	}

	var summary models.ReportSummary

	for _, p := range allProducts {
		p.Status = r.validator.NormalizeStatus(p.Status)

		_, mappingErr := r.mappings.Get(ctx, p.SKCode)
		hasMapping := !errors.Is(mappingErr, repo.ErrNotFound)
		if mappingErr != nil && !errors.Is(mappingErr, repo.ErrNotFound) {
			return models.ReconciliationReport{}, fmt.Errorf("check mapping %s: %w", p.SKCode, mappingErr)
		}

		if !hasMapping {
			if err := r.issues.Add(ctx, models.ReconciliationIssue{
				ID: r.nextID(), SKCode: p.SKCode, Type: models.IssueUnmappedSKU, Severity: models.SeverityHigh,
				Description: fmt.Sprintf("Product %s (%s) has no SKU mapping — invisible to reconciliation", p.SKCode, p.Name),
				DetectedAt:  now,
			}); err != nil {
				return models.ReconciliationReport{}, err
			}
			summary.UnmappedCount++
		}

		snap, hasInventory := snapshotMap[p.SKCode]
		if !hasInventory {
			continue
		}
		if err := r.checkOversell(ctx, snap, now, &summary); err != nil {
			return models.ReconciliationReport{}, err
		}
		if err := r.checkOOSButListed(ctx, snap, p, now, &summary); err != nil {
			return models.ReconciliationReport{}, err
		}
		if err := r.checkChannelDataMissing(ctx, snap, now); err != nil {
			return models.ReconciliationReport{}, err
		}
		if err := r.checkTotalMismatch(ctx, snap, now, &summary); err != nil {
			return models.ReconciliationReport{}, err
		}
		if err := r.checkStaleSync(ctx, snap, now, &summary); err != nil {
			return models.ReconciliationReport{}, err
		}
	}

	for _, snap := range allSnapshots {
		_, prodErr := r.products.Get(ctx, snap.SKCode)
		if errors.Is(prodErr, repo.ErrNotFound) {
			if err := r.issues.Add(ctx, models.ReconciliationIssue{
				ID: r.nextID(), SKCode: snap.SKCode, Type: models.IssueUnmappedSKU, Severity: models.SeverityMedium,
				Description: fmt.Sprintf("Inventory exists for %s but no product master entry found", snap.SKCode),
				DetectedAt:  now,
			}); err != nil {
				return models.ReconciliationReport{}, err
			}
		} else if prodErr != nil {
			return models.ReconciliationReport{}, fmt.Errorf("check product %s: %w", snap.SKCode, prodErr)
		}
	}

	valIssues := r.validator.ValidateProducts(allProducts)
	allIssues, err := r.issues.All(ctx)
	if err != nil {
		return models.ReconciliationReport{}, fmt.Errorf("fetch issues: %w", err)
	}

	var returnsInsight *models.ReturnsInsights
	returnRows, rerr := r.returns.All(ctx)
	if rerr != nil {
		return models.ReconciliationReport{}, fmt.Errorf("fetch returns: %w", rerr)
	}
	if len(returnRows) > 0 {
		ins := r.inspectReturns(ctx, returnRows)
		returnsInsight = &ins
	}

	r.logger.Info("reconciliation complete",
		"total_skus", len(allProducts), "issues", len(allIssues),
		"validation_issues", len(valIssues), "oversell_units", summary.TotalOversellUnits)

	return models.ReconciliationReport{
		RunID: fmt.Sprintf("RUN-%d", now.Unix()), RunAt: now, TotalSKUs: len(allProducts),
		Issues: allIssues, ValidationIssues: valIssues, Returns: returnsInsight, Summary: summary,
	}, nil
}

func (r *reconciliationServiceImpl) checkOversell(ctx context.Context, snap models.InventorySnapshot, now time.Time, summary *models.ReportSummary) error {
	totalListed := computeTotalListed(snap)
	if totalListed <= snap.WarehouseQty {
		return nil
	}
	delta := totalListed - snap.WarehouseQty
	severity := models.SeverityHigh
	if delta > r.cfg.CriticalOversellQty {
		severity = models.SeverityCritical
	}
	summary.OversellCount++
	summary.TotalOversellUnits += delta
	return r.issues.Add(ctx, models.ReconciliationIssue{
		ID: r.nextID(), SKCode: snap.SKCode, Type: models.IssueOversellRisk, Severity: severity,
		Description: fmt.Sprintf("Total listed (%d) exceeds warehouse stock (%d) by %d units", totalListed, snap.WarehouseQty, delta),
		Expected:    snap.WarehouseQty, Actual: totalListed, Delta: delta, DetectedAt: now,
	})
}

func (r *reconciliationServiceImpl) checkOOSButListed(ctx context.Context, snap models.InventorySnapshot, p models.Product, now time.Time, summary *models.ReportSummary) error {
	if snap.WarehouseQty > 0 {
		return nil
	}
	for _, cs := range snap.ChannelStocks {
		if cs.Quantity <= 0 {
			continue
		}
		desc := fmt.Sprintf("Warehouse stock is 0 but %s shows %d units listed", cs.Channel, cs.Quantity)
		if p.Status == "Discontinued" {
			desc += " (product is also marked Discontinued)"
		}
		if err := r.issues.Add(ctx, models.ReconciliationIssue{
			ID: r.nextID(), SKCode: snap.SKCode, Type: models.IssueListedWhileOOS, Severity: models.SeverityCritical,
			Channel: cs.Channel, Description: desc, Expected: 0, Actual: cs.Quantity, Delta: cs.Quantity, DetectedAt: now,
		}); err != nil {
			return err
		}
		summary.OOSListedCount++
	}
	return nil
}

func (r *reconciliationServiceImpl) checkChannelDataMissing(ctx context.Context, snap models.InventorySnapshot, now time.Time) error {
	for _, cs := range snap.ChannelStocks {
		if cs.Quantity < 0 {
			if err := r.issues.Add(ctx, models.ReconciliationIssue{
				ID: r.nextID(), SKCode: snap.SKCode, Type: models.IssueChannelDataMissing, Severity: models.SeverityMedium,
				Channel:     cs.Channel,
				Description: fmt.Sprintf("Negative or missing inventory data for %s on %s", snap.SKCode, cs.Channel),
				DetectedAt:  now,
			}); err != nil {
				return err
			}
		}
	}
	return nil
}

func (r *reconciliationServiceImpl) checkTotalMismatch(ctx context.Context, snap models.InventorySnapshot, now time.Time, summary *models.ReportSummary) error {
	computed := computeTotalListed(snap)
	if snap.TotalListed == 0 || snap.TotalListed == computed {
		return nil
	}
	summary.MismatchCount++
	return r.issues.Add(ctx, models.ReconciliationIssue{
		ID: r.nextID(), SKCode: snap.SKCode, Type: models.IssueTotalListedMismatch, Severity: models.SeverityMedium,
		Description: fmt.Sprintf("Reported total_listed (%d) != computed sum of channels (%d)", snap.TotalListed, computed),
		Expected:    computed, Actual: snap.TotalListed, Delta: snap.TotalListed - computed, DetectedAt: now,
	})
}

func (r *reconciliationServiceImpl) checkStaleSync(ctx context.Context, snap models.InventorySnapshot, now time.Time, summary *models.ReportSummary) error {
	for _, cs := range snap.ChannelStocks {
		if cs.LastSync.IsZero() || now.Sub(cs.LastSync) <= r.cfg.StaleSyncThreshold {
			continue
		}
		if err := r.issues.Add(ctx, models.ReconciliationIssue{
			ID: r.nextID(), SKCode: snap.SKCode, Type: models.IssueStaleSync, Severity: models.SeverityLow,
			Channel:     cs.Channel,
			Description: fmt.Sprintf("Last sync for %s on %s was %s (>%dd ago)", snap.SKCode, cs.Channel, cs.LastSync.Format("2006-01-02"), r.cfg.StaleSyncDays()),
			DetectedAt:  now,
		}); err != nil {
			return err
		}
		summary.StaleCount++
	}
	return nil
}

func (r *reconciliationServiceImpl) BuildUnifiedView(ctx context.Context) ([]models.UnifiedInventoryView, error) {
	allProducts, err := r.products.All(ctx)
	if err != nil {
		return nil, fmt.Errorf("fetch products: %w", err)
	}
	allSnapshots, err := r.inventory.All(ctx)
	if err != nil {
		return nil, fmt.Errorf("fetch inventory: %w", err)
	}
	snapshotMap := make(map[string]models.InventorySnapshot, len(allSnapshots))
	for _, s := range allSnapshots {
		snapshotMap[s.SKCode] = s
	}
	allIssues, err := r.issues.All(ctx)
	if err != nil {
		return nil, fmt.Errorf("fetch issues: %w", err)
	}
	issueMap := make(map[string][]models.IssueType)
	for _, iss := range allIssues {
		issueMap[iss.SKCode] = append(issueMap[iss.SKCode], iss.Type)
	}

	views := make([]models.UnifiedInventoryView, 0, len(allProducts))
	for _, p := range allProducts {
		snap := snapshotMap[p.SKCode]
		m, mappingErr := r.mappings.Get(ctx, p.SKCode)
		if mappingErr != nil && !errors.Is(mappingErr, repo.ErrNotFound) {
			return nil, fmt.Errorf("fetch mapping for %s: %w", p.SKCode, mappingErr)
		}
		mapStatus := models.MappingStatusUnmapped
		if mappingErr == nil {
			mapStatus = m.Status
		}
		channelQty := make(map[models.Channel]int)
		totalListed := 0
		for _, cs := range snap.ChannelStocks {
			channelQty[cs.Channel] = cs.Quantity
			totalListed += cs.Quantity
		}
		oversell := 0
		if totalListed > snap.WarehouseQty {
			oversell = totalListed - snap.WarehouseQty
		}
		var issueTypes []models.IssueType
		seen := make(map[models.IssueType]bool)
		for _, it := range issueMap[p.SKCode] {
			if !seen[it] {
				issueTypes = append(issueTypes, it)
				seen[it] = true
			}
		}
		views = append(views, models.UnifiedInventoryView{
			SKCode: p.SKCode, ProductName: p.Name, Category: p.Category,
			Status: r.validator.NormalizeStatus(p.Status), MappingStatus: mapStatus,
			WarehouseQty: snap.WarehouseQty, ChannelQty: channelQty,
			TotalListed: totalListed, OverSellRisk: oversell, Issues: issueTypes,
		})
	}
	return views, nil
}

func (r *reconciliationServiceImpl) AnalyzeReturns(ctx context.Context) (*models.ReturnsInsights, error) {
	rows, err := r.returns.All(ctx)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return &models.ReturnsInsights{ReturnsByPlatform: map[string]int{}}, nil
	}
	out := r.inspectReturns(ctx, rows)
	return &out, nil
}

func (r *reconciliationServiceImpl) inspectReturns(ctx context.Context, rows []models.ChannelReturn) models.ReturnsInsights {
	out := models.ReturnsInsights{
		TotalRows:         len(rows),
		ReturnsByPlatform: map[string]int{},
	}

	for _, row := range rows {
		pl := strings.ToLower(strings.TrimSpace(row.PlatformRaw))
		if pl != "" {
			out.ReturnsByPlatform[pl]++
		}
		sk := strings.TrimSpace(row.SKCode)
		if sk == "" {
			out.EmptySKCode++
			continue
		}
		if _, err := r.products.Get(ctx, sk); errors.Is(err, repo.ErrNotFound) {
			out.UnknownProduct++
			continue
		}
		mapRow, merr := r.mappings.Get(ctx, sk)
		if errors.Is(merr, repo.ErrNotFound) {
			out.NoMappingRecord++
			continue
		}
		if merr != nil {
			continue
		}
		switch mapRow.Status {
		case models.MappingStatusMapped:
			out.MappedSKUInMaster++
		case models.MappingStatusPartial:
			out.PartialSKUInMaster++
		default:
			out.UnmappedStatusSheet++
		}
	}
	return out
}

func computeTotalListed(snap models.InventorySnapshot) int {
	total := 0
	for _, cs := range snap.ChannelStocks {
		total += cs.Quantity
	}
	return total
}
