package usecase

import (
	"context"

	"github.com/charmingruby/dune/services/notification/internal/notification/model"
)

func (u *Usecase) List(ctx context.Context) ([]model.Notification, error) { return u.repo.List(ctx) }
