package usecase

import (
	"context"

	"github.com/charmingruby/dune/services/notification/internal/notification/model"
)

func (u *Usecase) List(ctx context.Context) ([]model.Notification, error) {
	notifications, err := u.repo.List(ctx)
	if err != nil {
		return nil, internalError("list notifications", err)
	}
	return notifications, nil
}
