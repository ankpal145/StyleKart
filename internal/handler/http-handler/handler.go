package httphandler

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/stylekart/inventory-system/internal/repo"
	"github.com/stylekart/inventory-system/pkg/models"

	mapping "github.com/stylekart/inventory-system/internal/service/mapping-service"
	reconciliation "github.com/stylekart/inventory-system/internal/service/reconciliation-service"
)

// Deps holds all shared dependencies for the HTTP handler layer.
type Deps struct {
	Products   repo.ProductRepo
	Mappings   repo.MappingRepo
	Inventory  repo.InventoryRepo
	Returns    repo.ReturnRepo
	Issues     repo.IssueRepo
	Mapper     *mapping.Service
	Reconciler *reconciliation.Reconciler
}

// Handlers contains all HTTP handler methods.
type Handlers struct {
	Deps *Deps
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		log.Printf("json encode error: %v", err)
	}
}

func (h *Handlers) Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"status": "ok",
		"time":   time.Now().Format(time.RFC3339),
	})
}

func (h *Handlers) ListInventory(w http.ResponseWriter, r *http.Request) {
	views := h.Deps.Reconciler.BuildUnifiedView()

	skuFilter := r.URL.Query().Get("sku")
	if skuFilter != "" {
		var filtered []models.UnifiedInventoryView
		for _, v := range views {
			if v.SKCode == skuFilter {
				filtered = append(filtered, v)
			}
		}
		writeJSON(w, http.StatusOK, map[string]any{"items": filtered, "count": len(filtered)})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"items": views, "count": len(views)})
}

func (h *Handlers) ListIssues(w http.ResponseWriter, r *http.Request) {
	allIssues := h.Deps.Issues.All()

	typeFilter := r.URL.Query().Get("type")
	severityFilter := r.URL.Query().Get("severity")

	var filtered []models.ReconciliationIssue
	for _, iss := range allIssues {
		if typeFilter != "" && string(iss.Type) != typeFilter {
			continue
		}
		if severityFilter != "" && string(iss.Severity) != severityFilter {
			continue
		}
		filtered = append(filtered, iss)
	}

	writeJSON(w, http.StatusOK, map[string]any{"items": filtered, "count": len(filtered)})
}

func (h *Handlers) MappingCoverage(w http.ResponseWriter, r *http.Request) {
	cov := h.Deps.Mapper.Coverage()
	writeJSON(w, http.StatusOK, cov)
}

func (h *Handlers) RunReconciliation(w http.ResponseWriter, r *http.Request) {
	report := h.Deps.Reconciler.Run()
	writeJSON(w, http.StatusOK, report)
}
