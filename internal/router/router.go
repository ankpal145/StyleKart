package router

import (
	"log"
	"net/http"
	"time"

	httphandler "github.com/stylekart/inventory-system/internal/handler/http-handler"
)

// NewRouter wires up all HTTP routes and returns a ready-to-serve mux.
func NewRouter(deps *httphandler.Deps) http.Handler {
	mux := http.NewServeMux()

	h := &httphandler.Handlers{Deps: deps}

	mux.HandleFunc("GET /health", h.Health)
	mux.HandleFunc("GET /v1/inventory", h.ListInventory)
	mux.HandleFunc("GET /v1/reconciliation/issues", h.ListIssues)
	mux.HandleFunc("GET /v1/mappings/coverage", h.MappingCoverage)
	mux.HandleFunc("POST /v1/reconciliation/run", h.RunReconciliation)

	return withLogging(mux)
}

func withLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start))
	})
}
