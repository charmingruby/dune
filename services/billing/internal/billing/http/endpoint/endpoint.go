package endpoint

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/charmingruby/dune/services/billing/internal/billing/usecase"
)

type Endpoint struct{ uc *usecase.Usecase }

func New(r chi.Router, uc *usecase.Usecase) {
	e := &Endpoint{uc: uc}
	r.Route("/v1", func(r chi.Router) {
		r.Post("/charges", e.createCharge)
		r.Get("/charges", e.listCharges)
		r.Get("/charges/{id}", e.getCharge)
		r.Post("/refunds", e.refundCharge)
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
func parseBody[T any](w http.ResponseWriter, r *http.Request) (T, bool) {
	var v T
	d := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	d.DisallowUnknownFields()
	if e := d.Decode(&v); e != nil {
		writeError(w, 400, "invalid_request", "invalid request body")
		return v, false
	}
	var x any
	if e := d.Decode(&x); !errors.Is(e, io.EOF) {
		writeError(w, 400, "invalid_request", "invalid request body")
		return v, false
	}
	return v, true
}
