package endpoint

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/charmingruby/erebor/httpx"

	"github.com/chairmanruby/dune/pkg/api"

	"github.com/charmingruby/dune/apps/customer/internal/customer/usecase"
)

func (e *Endpoint) GetCustomerV1(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.GetPathParam(r, "id")
	if err != nil {
		httpx.WriteErrorResponse(w, http.StatusBadRequest, httpx.ErrorResponse{Message: "invalid customer id"})
		return
	}
	customer, err := e.uc.GetCustomer(r.Context(), id)
	if errors.Is(err, usecase.ErrNotFound) {
		httpx.WriteErrorResponse(w, http.StatusNotFound, httpx.ErrorResponse{Message: "customer not found"})
		return
	}
	if err != nil {
		slog.ErrorContext(r.Context(), "customer lookup failed", "error", err)
		httpx.WriteErrorResponse(
			w,
			http.StatusInternalServerError,
			httpx.ErrorResponse{Message: "Internal Server Error"},
		)
		return
	}
	httpx.WriteOKResponse(w, api.CustomerResponse{
		ID:       customer.ID,
		Name:     customer.Name,
		Email:    customer.Email,
		Document: customer.Document,
	})
}
