package endpoint

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/charmingruby/erebor/httpx"
	"github.com/charmingruby/erebor/validator"

	"github.com/charmingruby/dune/services/customer/internal/customer/usecase"
)

func (e *Endpoint) GetCustomerV1(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.GetPathParam(r, "id")
	if err != nil {
		writeError(w, 400, "invalid_request", "invalid customer id")
		return
	}
	if err := validator.Validate(struct {
		ID string `validate:"required,uuid"`
	}{ID: id}); err != nil {
		writeError(w, 400, "invalid_request", "invalid customer id")
		return
	}
	customer, err := e.uc.GetCustomer(r.Context(), id)
	if errors.Is(err, usecase.ErrNotFound) {
		writeError(w, 404, "not_found", "customer not found")
		return
	}
	if err != nil {
		slog.ErrorContext(r.Context(), "customer lookup failed", "error", err)
		writeError(w, 500, "internal_error", "Internal Server Error")
		return
	}
	httpx.WriteOKResponse(w, customer)
}

// writeError preserves the frozen API error envelope.
func writeError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	}{code, message})
}
