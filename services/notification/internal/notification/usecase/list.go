package usecase

import (
	"context"
	"fmt"

	"github.com/charmingruby/dune/services/notification/internal/notification/model"
)

func (u *Usecase) List(ctx context.Context) ([]model.Notification, error) {
	notifications, err := u.repo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("%w: list notifications: %w", ErrInternal, err)
	}

	return notifications, nil
}
