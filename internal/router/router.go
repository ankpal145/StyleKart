package router

import (
	"log/slog"
	"net/http"

	"github.com/stylekart/inventory-system/internal/handler"
	"github.com/stylekart/inventory-system/pkg/middleware"
)

func NewRouter(handlers *handler.Handlers, logger *slog.Logger) http.Handler {
	mux := http.NewServeMux()

	h := handlers.HTTP

	mux.HandleFunc("GET /health", h.Health)
	mux.HandleFunc("GET /v1/inventory", h.ListInventory)
	mux.HandleFunc("GET /v1/reconciliation/issues", h.ListIssues)
	mux.HandleFunc("GET /v1/mappings/coverage", h.MappingCoverage)
	mux.HandleFunc("POST /v1/reconciliation/run", h.RunReconciliation)

	return middleware.Chain(mux,
		middleware.Recovery(logger),
		middleware.RequestID,
		middleware.CORS,
		middleware.Logging(logger),
	)
}
