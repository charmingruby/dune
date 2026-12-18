package endpoint

import (
	"errors"
	"net/http"

	"github.com/charmingruby/erebor/httpx"
	"github.com/go-chi/chi/v5"

	"github.com/charmingruby/dune/apps/notification/internal/notification/usecase"
)

type Endpoint struct{ uc *usecase.Usecase }

func New(r chi.Router, u *usecase.Usecase) *Endpoint {
	e := &Endpoint{uc: u}
	r.Post("/v1/notifications", e.CreateNotificationV1)
	r.Get("/v1/notifications", e.ListNotificationsV1)
	return e
}

func handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, usecase.ErrCustomerNotFound):
		httpx.WriteErrorResponse(w, http.StatusNotFound, httpx.ErrorResponse{Message: "customer not found"})
	case errors.Is(err, usecase.ErrUpstreamTimeout):
		httpx.WriteErrorResponse(
			w,
			http.StatusGatewayTimeout,
			httpx.ErrorResponse{Message: "customer upstream timeout"},
		)
	case errors.Is(err, usecase.ErrUpstream):
		httpx.WriteErrorResponse(w, http.StatusBadGateway, httpx.ErrorResponse{Message: "customer upstream failure"})
	default:
		httpx.WriteErrorResponse(
			w,
			http.StatusInternalServerError,
			httpx.ErrorResponse{Message: "Internal Server Error"},
		)
	}
}
