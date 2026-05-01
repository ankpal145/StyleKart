package reconciliation

import (
	"fmt"
	"time"

	"github.com/stylekart/inventory-system/internal/repo"
	"github.com/stylekart/inventory-system/pkg/models"

	mapping "github.com/stylekart/inventory-system/internal/service/mapping-service"
	validation "github.com/stylekart/inventory-system/internal/service/validation-service"
)

const staleSyncThreshold = 7 * 24 * time.Hour

// Reconciler compares warehouse ground truth against channel listings and flags issues.
type Reconciler struct {
	products  repo.ProductRepo
	mappings  repo.MappingRepo
	inventory repo.InventoryRepo
	issues    repo.IssueRepo
	mapper    *mapping.Service
	seq       int
}

func NewReconciler(
	products repo.ProductRepo,
	mappings repo.MappingRepo,
	inventory repo.InventoryRepo,
	issues repo.IssueRepo,
	mapper *mapping.Service,
) *Reconciler {
	return &Reconciler{
		products:  products,
		mappings:  mappings,
		inventory: inventory,
		issues:    issues,
		mapper:    mapper,
	}
}

func (r *Reconciler) nextID() string {
	r.seq++
	return fmt.Sprintf("ISS-%04d", r.seq)
}

// Run executes a full reconciliation pass and returns a report.
func (r *Reconciler) Run() models.ReconciliationReport {
	r.issues.Clear()
	r.seq = 0
	now := time.Now()

	allProducts := r.products.All()
	allSnapshots := r.inventory.All()

	snapshotMap := make(map[string]models.InventorySnapshot, len(allSnapshots))
	for _, s := range allSnapshots {
		snapshotMap[s.SKCode] = s
	}

	var summary models.ReportSummary

	for _, p := range allProducts {
		p.Status = validation.NormalizeStatus(p.Status)

		snap, hasInventory := snapshotMap[p.SKCode]
		_, hasMapping := r.mappings.Get(p.SKCode)

		if !hasMapping {
			issue := models.ReconciliationIssue{
				ID:          r.nextID(),
				SKCode:      p.SKCode,
				Type:        models.IssueUnmappedSKU,
				Severity:    models.SeverityHigh,
				Description: fmt.Sprintf("Product %s (%s) has no SKU mapping — invisible to reconciliation", p.SKCode, p.Name),
				DetectedAt:  now,
			}
			r.issues.Add(issue)
			summary.UnmappedCount++
		}

		if !hasInventory {
			continue
		}

		r.checkOversell(snap, now, &summary)
		r.checkOOSButListed(snap, p, now, &summary)
		r.checkChannelDataMissing(snap, now, &summary)
		r.checkTotalMismatch(snap, now, &summary)
		r.checkStaleSync(snap, now, &summary)
	}

	for _, snap := range allSnapshots {
		if _, exists := r.products.Get(snap.SKCode); !exists {
			issue := models.ReconciliationIssue{
				ID:          r.nextID(),
				SKCode:      snap.SKCode,
				Type:        models.IssueUnmappedSKU,
				Severity:    models.SeverityMedium,
				Description: fmt.Sprintf("Inventory exists for %s but no product master entry found", snap.SKCode),
				DetectedAt:  now,
			}
			r.issues.Add(issue)
		}
	}

	valIssues := validation.ValidateProducts(allProducts)

	return models.ReconciliationReport{
		RunID:            fmt.Sprintf("RUN-%d", now.Unix()),
		RunAt:            now,
		TotalSKUs:        len(allProducts),
		Issues:           r.issues.All(),
		ValidationIssues: valIssues,
		Summary:          summary,
	}
}

func (r *Reconciler) checkOversell(snap models.InventorySnapshot, now time.Time, summary *models.ReportSummary) {
	totalListed := computeTotalListed(snap)
	if totalListed > snap.WarehouseQty {
		delta := totalListed - snap.WarehouseQty
		severity := models.SeverityHigh
		if delta > 50 {
			severity = models.SeverityCritical
		}
		issue := models.ReconciliationIssue{
			ID:          r.nextID(),
			SKCode:      snap.SKCode,
			Type:        models.IssueOversellRisk,
			Severity:    severity,
			Description: fmt.Sprintf("Total listed (%d) exceeds warehouse stock (%d) by %d units", totalListed, snap.WarehouseQty, delta),
			Expected:    snap.WarehouseQty,
			Actual:      totalListed,
			Delta:       delta,
			DetectedAt:  now,
		}
		r.issues.Add(issue)
		summary.OversellCount++
		summary.TotalOversellUnits += delta
	}
}

func (r *Reconciler) checkOOSButListed(snap models.InventorySnapshot, p models.Product, now time.Time, summary *models.ReportSummary) {
	if snap.WarehouseQty > 0 {
		return
	}
	for _, cs := range snap.ChannelStocks {
		if cs.Quantity > 0 {
			sev := models.SeverityCritical
			desc := fmt.Sprintf("Warehouse stock is 0 but %s shows %d units listed", cs.Channel, cs.Quantity)
			if p.Status == "Discontinued" {
				desc += " (product is also marked Discontinued)"
			}
			issue := models.ReconciliationIssue{
				ID:          r.nextID(),
				SKCode:      snap.SKCode,
				Type:        models.IssueListedWhileOOS,
				Severity:    sev,
				Channel:     cs.Channel,
				Description: desc,
				Expected:    0,
				Actual:      cs.Quantity,
				Delta:       cs.Quantity,
				DetectedAt:  now,
			}
			r.issues.Add(issue)
			summary.OOSListedCount++
		}
	}
}

func (r *Reconciler) checkChannelDataMissing(snap models.InventorySnapshot, now time.Time, summary *models.ReportSummary) {
	for _, cs := range snap.ChannelStocks {
		if cs.Quantity < 0 {
			issue := models.ReconciliationIssue{
				ID:          r.nextID(),
				SKCode:      snap.SKCode,
				Type:        models.IssueChannelDataMissing,
				Severity:    models.SeverityMedium,
				Channel:     cs.Channel,
				Description: fmt.Sprintf("Negative or missing inventory data for %s on %s", snap.SKCode, cs.Channel),
				DetectedAt:  now,
			}
			r.issues.Add(issue)
		}
	}
}

func (r *Reconciler) checkTotalMismatch(snap models.InventorySnapshot, now time.Time, summary *models.ReportSummary) {
	computed := computeTotalListed(snap)
	if snap.TotalListed > 0 && snap.TotalListed != computed {
		issue := models.ReconciliationIssue{
			ID:          r.nextID(),
			SKCode:      snap.SKCode,
			Type:        models.IssueTotalListedMismatch,
			Severity:    models.SeverityMedium,
			Description: fmt.Sprintf("Reported total_listed (%d) != computed sum of channels (%d)", snap.TotalListed, computed),
			Expected:    computed,
			Actual:      snap.TotalListed,
			Delta:       snap.TotalListed - computed,
			DetectedAt:  now,
		}
		r.issues.Add(issue)
		summary.MismatchCount++
	}
}

func (r *Reconciler) checkStaleSync(snap models.InventorySnapshot, now time.Time, summary *models.ReportSummary) {
	for _, cs := range snap.ChannelStocks {
		if !cs.LastSync.IsZero() && now.Sub(cs.LastSync) > staleSyncThreshold {
			issue := models.ReconciliationIssue{
				ID:          r.nextID(),
				SKCode:      snap.SKCode,
				Type:        models.IssueStaleSync,
				Severity:    models.SeverityLow,
				Channel:     cs.Channel,
				Description: fmt.Sprintf("Last sync for %s on %s was %s (>7 days ago)", snap.SKCode, cs.Channel, cs.LastSync.Format("2006-01-02")),
				DetectedAt:  now,
			}
			r.issues.Add(issue)
			summary.StaleCount++
		}
	}
}

// BuildUnifiedView creates the aggregated inventory view across all SKUs.
func (r *Reconciler) BuildUnifiedView() []models.UnifiedInventoryView {
	allProducts := r.products.All()
	allSnapshots := r.inventory.All()

	snapshotMap := make(map[string]models.InventorySnapshot, len(allSnapshots))
	for _, s := range allSnapshots {
		snapshotMap[s.SKCode] = s
	}

	allIssues := r.issues.All()
	issueMap := make(map[string][]models.IssueType)
	for _, iss := range allIssues {
		issueMap[iss.SKCode] = append(issueMap[iss.SKCode], iss.Type)
	}

	var views []models.UnifiedInventoryView
	for _, p := range allProducts {
		snap := snapshotMap[p.SKCode]
		m, _ := r.mappings.Get(p.SKCode)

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
			SKCode:        p.SKCode,
			ProductName:   p.Name,
			Category:      p.Category,
			Status:        validation.NormalizeStatus(p.Status),
			MappingStatus: m.Status,
			WarehouseQty:  snap.WarehouseQty,
			ChannelQty:    channelQty,
			TotalListed:   totalListed,
			OverSellRisk:  oversell,
			Issues:        issueTypes,
		})
	}

	return views
}

func computeTotalListed(snap models.InventorySnapshot) int {
	total := 0
	for _, cs := range snap.ChannelStocks {
		total += cs.Quantity
	}
	return total
}
