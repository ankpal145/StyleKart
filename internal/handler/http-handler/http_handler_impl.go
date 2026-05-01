package httphandler

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/stylekart/inventory-system/internal/dto"
	issuerepo "github.com/stylekart/inventory-system/internal/repo/issue-repo"
	mapping "github.com/stylekart/inventory-system/internal/service/mapping-service"
	reconciliation "github.com/stylekart/inventory-system/internal/service/reconciliation-service"
	"github.com/stylekart/inventory-system/pkg/logger"
	"github.com/stylekart/inventory-system/pkg/middleware"
	"github.com/stylekart/inventory-system/pkg/models"
)

type httpHandlerImpl struct {
	logger     *logger.Logger
	issues     issuerepo.IssueRepo
	reconciler reconciliation.ReconciliationService
	mapper     mapping.MappingService
}

func NewHTTPHandler(
	log *logger.Logger,
	issues issuerepo.IssueRepo,
	reconciler reconciliation.ReconciliationService,
	mapper mapping.MappingService,
) HTTPHandler {
	return &httpHandlerImpl{
		logger: log.With("handler", "http"), issues: issues,
		reconciler: reconciler, mapper: mapper,
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func (h *httpHandlerImpl) writeError(w http.ResponseWriter, r *http.Request, status int, err error) {
	reqID := middleware.RequestIDFromContext(r.Context())
	h.logger.ErrorWithCtx(r.Context(), "request failed", "error", err, "method", r.Method, "path", r.URL.Path)
	writeJSON(w, status, dto.ErrorResponse{Error: err.Error(), RequestID: reqID})
}

func (h *httpHandlerImpl) Health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "time": time.Now().Format(time.RFC3339)})
}

func (h *httpHandlerImpl) ListInventory(w http.ResponseWriter, r *http.Request) {
	views, err := h.reconciler.BuildUnifiedView(r.Context())
	if err != nil {
		h.writeError(w, r, http.StatusInternalServerError, err)
		return
	}
	if skuFilter := r.URL.Query().Get("sku"); skuFilter != "" {
		var filtered []models.UnifiedInventoryView
		for _, v := range views {
			if v.SKCode == skuFilter {
				filtered = append(filtered, v)
			}
		}
		writeJSON(w, http.StatusOK, dto.ListResponse{Items: filtered, Count: len(filtered)})
		return
	}
	writeJSON(w, http.StatusOK, dto.ListResponse{Items: views, Count: len(views)})
}

func (h *httpHandlerImpl) ListIssues(w http.ResponseWriter, r *http.Request) {
	allIssues, err := h.issues.All(r.Context())
	if err != nil {
		h.writeError(w, r, http.StatusInternalServerError, err)
		return
	}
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
	writeJSON(w, http.StatusOK, dto.ListResponse{Items: filtered, Count: len(filtered)})
}

func (h *httpHandlerImpl) MappingCoverage(w http.ResponseWriter, r *http.Request) {
	cov, err := h.mapper.Coverage(r.Context())
	if err != nil {
		h.writeError(w, r, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, cov)
}

func (h *httpHandlerImpl) RunReconciliation(w http.ResponseWriter, r *http.Request) {
	report, err := h.reconciler.Run(r.Context())
	if err != nil {
		h.writeError(w, r, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, report)
}
