package endpoint

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"

	"github.com/charmingruby/dune/services/notification/internal/notification/client"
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
	var timeout net.Error
	switch {
	case errors.Is(err, client.ErrNotFound):
		writeError(w, 404, "not_found")
	case errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &timeout) && timeout.Timeout()):
		writeError(w, 504, "upstream_failure")
	case errors.Is(err, client.ErrUpstream):
		writeError(w, 502, "upstream_failure")
	default:
		writeError(w, 500, "internal_error")
	}
}
