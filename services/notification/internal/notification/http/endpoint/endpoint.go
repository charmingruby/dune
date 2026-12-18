package endpoint

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/charmingruby/dune/services/notification/internal/notification/usecase"
)

type Endpoint struct{ uc *usecase.Usecase }

func New(r chi.Router, u *usecase.Usecase) *Endpoint {
	e := &Endpoint{uc: u}
	r.Post("/v1/notifications", e.CreateNotificationV1)
	r.Get("/v1/notifications", e.ListNotificationsV1)
	return e
}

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
		writeError(w, http.StatusNotFound, "not_found")
	case errors.Is(err, usecase.ErrUpstreamTimeout):
		writeError(w, http.StatusGatewayTimeout, "upstream_failure")
	case errors.Is(err, usecase.ErrUpstream):
		writeError(w, http.StatusBadGateway, "upstream_failure")
	default:
		writeError(w, http.StatusInternalServerError, "internal_error")
	}
}
