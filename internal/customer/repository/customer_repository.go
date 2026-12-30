package repository

import (
	"context"

	"github.com/charmingruby/erebor/store/postgrex"

	"github.com/charmingruby/dune/internal/customer/model"
)

const findCustomerQuery = "find customer"

var customerQueries = map[string]string{
	findCustomerQuery: `SELECT id, name, email, document FROM customers WHERE id=$1`,
}

type CustomerRepository struct{ stmts *postgrex.Statements }

func NewCustomerRepository(db postgrex.Querier) (*CustomerRepository, error) {
	stmts, err := postgrex.Prepare(db, customerQueries)
	if err != nil {
		return nil, err
	}
	return &CustomerRepository{stmts: stmts}, nil
}

func (r *CustomerRepository) FindByID(ctx context.Context, id string) (*model.Customer, error) {
	return postgrex.One[model.Customer](ctx, r.stmts, findCustomerQuery, id)
}
