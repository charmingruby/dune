package usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/charmingruby/dune/services/customer/internal/customer/model"
)

var ErrNotFound = errors.New("customer not found")
var ErrInternal = errors.New("customer lookup failed")

func (u *Usecase) GetCustomer(ctx context.Context, id string) (*model.Customer, error) {
	customer, err := u.customers.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("%w: find customer: %w", ErrInternal, err)
	}
	if customer == nil {
		return nil, ErrNotFound
	}
	return customer, nil
}
