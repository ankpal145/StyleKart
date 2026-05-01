package httphandler

import "net/http"

type HTTPHandler interface {
	Health(w http.ResponseWriter, r *http.Request)
	ListInventory(w http.ResponseWriter, r *http.Request)
	ListIssues(w http.ResponseWriter, r *http.Request)
	MappingCoverage(w http.ResponseWriter, r *http.Request)
	RunReconciliation(w http.ResponseWriter, r *http.Request)
}
