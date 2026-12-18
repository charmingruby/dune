package usecase

import (
	"github.com/charmingruby/dune/services/notification/internal/notification/client"
	"github.com/charmingruby/dune/services/notification/internal/notification/repository"
)

type Usecase struct {
	repo      *repository.NotificationRepository
	customers client.CustomerReader
}

func New(r *repository.NotificationRepository, c client.CustomerReader) *Usecase {
	return &Usecase{r, c}
}
