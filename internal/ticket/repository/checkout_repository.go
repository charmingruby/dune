package repository

import (
	"context"

	"github.com/charmingruby/erebor/store/postgrex"

	"github.com/charmingruby/dune/internal/ticket/model"
)

const (
	reserveCheckoutQuery = "reserve checkout"
	findCheckoutQuery    = "find checkout"
	payCheckoutQuery     = "pay checkout"
	cancelCheckoutQuery  = "cancel checkout"
	confirmCheckoutQuery = "confirm checkout"
)

var checkoutQueries = map[string]string{
	reserveCheckoutQuery: `INSERT INTO checkouts (id,event_id,lot_id,customer_id,status,price_cents,currency)
 SELECT $1,event_id,id,$4,'reserved',price_cents,currency FROM lots WHERE event_id=$2 AND id=$3 RETURNING *`,
	findCheckoutQuery: `SELECT * FROM checkouts WHERE id=$1`,
	payCheckoutQuery: `UPDATE checkouts SET status='paid',charge_id=$2,state_at_pay=$3,code=$4
 WHERE id=$1 AND status='reserved' RETURNING *`,
	cancelCheckoutQuery:  `UPDATE checkouts SET status='cancelled' WHERE id=$1 AND status='reserved' RETURNING *`,
	confirmCheckoutQuery: `UPDATE checkouts SET confirmation_status='registered' WHERE id=$1 AND status='paid'`,
}

type CheckoutRepository struct{ stmts *postgrex.Statements }

func NewCheckoutRepository(db postgrex.Querier) (*CheckoutRepository, error) {
	stmts, err := postgrex.Prepare(db, checkoutQueries)
	if err != nil {
		return nil, err
	}

	return &CheckoutRepository{stmts: stmts}, nil
}

func (r *CheckoutRepository) Reserve(
	ctx context.Context,
	eventID, lotID, customerID, id string,
) (*model.Checkout, error) {
	return postgrex.One[model.Checkout](ctx, r.stmts, reserveCheckoutQuery, id, eventID, lotID, customerID)
}

func (r *CheckoutRepository) FindByID(ctx context.Context, id string) (*model.Checkout, error) {
	return postgrex.One[model.Checkout](ctx, r.stmts, findCheckoutQuery, id)
}

func (r *CheckoutRepository) Pay(ctx context.Context, id, chargeID, state, code string) (*model.Checkout, error) {
	return postgrex.One[model.Checkout](ctx, r.stmts, payCheckoutQuery, id, chargeID, state, code)
}

func (r *CheckoutRepository) Cancel(ctx context.Context, id string) (*model.Checkout, error) {
	return postgrex.One[model.Checkout](ctx, r.stmts, cancelCheckoutQuery, id)
}

func (r *CheckoutRepository) Confirm(ctx context.Context, id string) error {
	return postgrex.Exec(ctx, r.stmts, confirmCheckoutQuery, id)
}
