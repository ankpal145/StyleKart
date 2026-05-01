package dto

type ListResponse struct {
	Items any `json:"items"`
	Count int `json:"count"`
}

type ErrorResponse struct {
	Error     string `json:"error"`
	RequestID string `json:"request_id,omitempty"`
}
