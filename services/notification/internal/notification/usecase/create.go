package usecase

import (
	"context"

	"github.com/charmingruby/dune/services/notification/internal/notification/model"
)

func (u *Usecase) Create(ctx context.Context, n model.Notification) (*model.Notification, bool, error) {
	old, err := u.repo.Find(ctx, n.TicketID)
	if err != nil || old != nil {
		return old, false, err
	}
	c, err := u.customers.Read(ctx, n.CustomerID)
	if err != nil {
		return nil, false, err
	}
	n.Name = c.Name
	n.Email = c.Email
	saved, err := u.repo.Insert(ctx, n)
	if err != nil {
		return nil, false, err
	}
	if saved != nil {
		return saved, true, nil
	}
	saved, err = u.repo.Find(ctx, n.TicketID)
	return saved, false, err
}
