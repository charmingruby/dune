package endpoint

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/charmingruby/erebor/httpx"
	"github.com/go-chi/chi/v5"

	"github.com/charmingruby/dune/apps/billing/internal/billing/usecase"
)

type Endpoint struct{ uc *usecase.Usecase }

func New(r chi.Router, uc *usecase.Usecase) {
	e := &Endpoint{uc: uc}
	r.Route("/v1", func(r chi.Router) {
		r.Post("/charges", e.CreateChargeV1)
		r.Get("/charges", e.ListChargesV1)
		r.Get("/charges/{id}", e.GetChargeV1)
		r.Post("/refunds", e.RefundChargeV1)
	})
}

func handleError(w http.ResponseWriter, r *http.Request, err error, internalMessage string) {
	switch {
	case errors.Is(err, usecase.ErrNotFound):
		httpx.WriteErrorResponse(w, http.StatusNotFound, httpx.ErrorResponse{Message: "charge not found"})
	case errors.Is(err, usecase.ErrConflict):
		httpx.WriteErrorResponse(w, http.StatusConflict, httpx.ErrorResponse{Message: "charge already refunded"})
	default:
		slog.ErrorContext(r.Context(), "billing request failed", "error", err)
		httpx.WriteErrorResponse(w, http.StatusInternalServerError, httpx.ErrorResponse{Message: internalMessage})
	}
}
