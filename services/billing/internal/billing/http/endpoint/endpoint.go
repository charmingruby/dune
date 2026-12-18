package endpoint

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/charmingruby/erebor/httpx"

	"github.com/charmingruby/dune/services/billing/internal/billing/usecase"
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

type errorResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func writeError(w http.ResponseWriter, s int, c, m string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(s)
	_ = json.NewEncoder(w).Encode(errorResponse{Code: c, Message: m})
}

type billingParseWriter struct {
	http.ResponseWriter
	status int
}

func (w *billingParseWriter) WriteHeader(status int) { w.status = status }

func (w *billingParseWriter) Write(body []byte) (int, error) {
	if w.status >= http.StatusBadRequest {
		writeError(w.ResponseWriter, w.status, "invalid_request", "invalid request body")
		return len(body), nil
	}
	w.ResponseWriter.WriteHeader(w.status)
	return w.ResponseWriter.Write(body)
}

func handleError(w http.ResponseWriter, r *http.Request, err error, internalMessage string) {
	switch {
	case errors.Is(err, usecase.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "charge not found")
	case errors.Is(err, usecase.ErrConflict):
		writeError(w, http.StatusConflict, "conflict", "charge already refunded")
	default:
		slog.ErrorContext(r.Context(), "billing request failed", "error", err)
		writeError(w, http.StatusInternalServerError, "internal_error", internalMessage)
	}
}

func parseBody[T any](w http.ResponseWriter, r *http.Request) (*T, bool) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	parsed, err := httpx.ParseRequest[T](&billingParseWriter{ResponseWriter: w}, r)
	return parsed, err == nil
}
