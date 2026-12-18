package endpoint

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/charmingruby/dune/services/notification/internal/notification/usecase"
)

func write(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func writeError(w http.ResponseWriter, status int, code string) {
	write(w, status, struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	}{code, http.StatusText(status)})
}
func handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, usecase.ErrCustomerNotFound):
		writeError(w, 404, "not_found")
	case errors.Is(err, usecase.ErrUpstreamTimeout):
		writeError(w, 504, "upstream_failure")
	case errors.Is(err, usecase.ErrUpstream):
		writeError(w, 502, "upstream_failure")
	default:
		writeError(w, 500, "internal_error")
	}
}
