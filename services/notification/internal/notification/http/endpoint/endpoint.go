package endpoint

import (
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
