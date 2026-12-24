package usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/charmingruby/dune/apps/notification/internal/notification/model"
)

type CreateNotificationInput struct {
	TicketID   string
	CustomerID string
	Code       string
	Message    string
}

func (u *Usecase) CreateNotification(ctx context.Context, in CreateNotificationInput) (*model.Notification, error) {
	old, err := u.repo.Find(ctx, in.TicketID)
	if err != nil {
		return nil, fmt.Errorf("%w: find existing notification: %w", ErrInternal, err)
	}

	if old != nil {
		return old, nil
	}

	c, err := u.customers.Read(ctx, in.CustomerID)
	if err != nil {
		return nil, mapCustomerError(err)
	}

	n := model.Notification{
		TicketID:   in.TicketID,
		CustomerID: in.CustomerID,
		Name:       c.Name,
		Email:      c.Email,
		Code:       in.Code,
		Message:    in.Message,
	}

	saved, err := u.repo.Insert(ctx, n)
	if err != nil {
		return nil, fmt.Errorf("%w: insert notification: %w", ErrInternal, err)
	}

	if saved != nil {
		return saved, nil
	}

	saved, err = u.repo.Find(ctx, n.TicketID)
	if err != nil {
		return nil, fmt.Errorf("%w: find notification after insert conflict: %w", ErrInternal, err)
	}
	if saved == nil {
		return nil, fmt.Errorf(
			"%w: find notification after insert conflict: %w",
			ErrInternal,
			errors.New("notification not found after insert conflict"),
		)
	}

	return saved, nil
}
