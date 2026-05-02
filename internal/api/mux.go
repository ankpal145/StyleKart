package api

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/stylekart/inventory-system/internal/repo"
	"github.com/stylekart/inventory-system/internal/service"
	"github.com/stylekart/inventory-system/pkg/logger"
	"github.com/stylekart/inventory-system/pkg/middleware"
	"github.com/stylekart/inventory-system/pkg/models"
)

type listResponse struct {
	Items any `json:"items"`
	Count int `json:"count"`
}

type errorResponse struct {
	Error     string `json:"error"`
	RequestID string `json:"request_id,omitempty"`
}

type server struct {
	log       *logger.Logger
	issues    repo.IssueRepo
	reconcile service.ReconciliationService
	mapper    service.MappingService
}

// NewMux returns the HTTP handler: routes + middleware (recovery, request ID, CORS, access log).
func NewMux(services *service.Services, issues repo.IssueRepo, log *logger.Logger) http.Handler {
	h := &server{
		log:       log.With("handler", "http"),
		issues:    issues,
		reconcile: services.Reconciliation,
		mapper:    services.Mapping,
	}
	raw := log.GetLogger()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", h.health)
	mux.HandleFunc("GET /v1/inventory", h.listInventory)
	mux.HandleFunc("GET /v1/reconciliation/issues", h.listIssues)
	mux.HandleFunc("GET /v1/mappings/coverage", h.mappingCoverage)
	mux.HandleFunc("GET /v1/returns/summary", h.returnsSummary)
	mux.HandleFunc("POST /v1/reconciliation/run", h.runReconciliation)

	return middleware.Chain(mux,
		middleware.Recovery(raw),
		middleware.RequestID,
		middleware.CORS,
		middleware.Logging(raw),
	)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func (h *server) writeError(w http.ResponseWriter, r *http.Request, status int, err error) {
	reqID := middleware.RequestIDFromContext(r.Context())
	h.log.ErrorWithCtx(r.Context(), "request failed", "error", err, "method", r.Method, "path", r.URL.Path)
	writeJSON(w, status, errorResponse{Error: err.Error(), RequestID: reqID})
}

func (h *server) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "time": time.Now().Format(time.RFC3339)})
}

func (h *server) listInventory(w http.ResponseWriter, r *http.Request) {
	views, err := h.reconcile.BuildUnifiedView(r.Context())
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
		writeJSON(w, http.StatusOK, listResponse{Items: filtered, Count: len(filtered)})
		return
	}
	writeJSON(w, http.StatusOK, listResponse{Items: views, Count: len(views)})
}

func (h *server) listIssues(w http.ResponseWriter, r *http.Request) {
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
	writeJSON(w, http.StatusOK, listResponse{Items: filtered, Count: len(filtered)})
}

func (h *server) mappingCoverage(w http.ResponseWriter, r *http.Request) {
	cov, err := h.mapper.Coverage(r.Context())
	if err != nil {
		h.writeError(w, r, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, cov)
}

func (h *server) returnsSummary(w http.ResponseWriter, r *http.Request) {
	ins, err := h.reconcile.AnalyzeReturns(r.Context())
	if err != nil {
		h.writeError(w, r, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, ins)
}

func (h *server) runReconciliation(w http.ResponseWriter, r *http.Request) {
	report, err := h.reconcile.Run(r.Context())
	if err != nil {
		h.writeError(w, r, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, report)
}
