package usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/charmingruby/dune/services/customer/internal/customer/model"
)

var ErrNotFound = errors.New("customer not found")

func (u *Usecase) GetCustomer(ctx context.Context, id string) (*model.Customer, error) {
	customer, err := u.customers.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("find customer: %w", err)
	}
	if customer == nil {
		return nil, ErrNotFound
	}
	return customer, nil
}
