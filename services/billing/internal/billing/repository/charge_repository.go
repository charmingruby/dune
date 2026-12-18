package repository

import (
	"context"
	"time"

	"github.com/charmingruby/erebor/store/postgrex"

	"github.com/charmingruby/dune/services/billing/internal/billing/model"
)

const (
	createChargeQuery       = "create charge"
	findChargeByTicketQuery = "find charge by ticket"
	findChargeByIDQuery     = "find charge by id"
	listChargesQuery        = "list charges"
	refundChargeQuery       = "refund charge"
)

var chargeQueries = map[string]string{
	createChargeQuery:       `INSERT INTO charges (id,ticket_id,amount_cents,currency,status,created_at,updated_at) VALUES ($1,$2,$3,$4,$5,$6,$7) ON CONFLICT (ticket_id) DO NOTHING`,
	findChargeByTicketQuery: `SELECT * FROM charges WHERE ticket_id=$1`,
	findChargeByIDQuery:     `SELECT * FROM charges WHERE id=$1`,
	listChargesQuery:        `SELECT * FROM charges ORDER BY created_at,id`,
	refundChargeQuery:       `UPDATE charges SET status='refunded',updated_at=$2 WHERE id=$1 AND status='paid' RETURNING *`,
}

type ChargeRepository struct{ stmts *postgrex.Statements }

func NewChargeRepository(db postgrex.Querier) (*ChargeRepository, error) {
	stmts, err := postgrex.Prepare(db, chargeQueries)
	if err != nil {
		return nil, err
	}
	return &ChargeRepository{stmts: stmts}, nil
}
func (r *ChargeRepository) Create(ctx context.Context, c *model.Charge) error {
	return postgrex.Exec(ctx, r.stmts, createChargeQuery,
		c.ID,
		c.TicketID,
		c.AmountCents,
		c.Currency,
		c.Status,
		c.CreatedAt,
		c.UpdatedAt,
	)
}
func (r *ChargeRepository) FindByTicket(ctx context.Context, id string) (*model.Charge, error) {
	return postgrex.One[model.Charge](ctx, r.stmts, findChargeByTicketQuery, id)
}
func (r *ChargeRepository) FindByID(ctx context.Context, id string) (*model.Charge, error) {
	return postgrex.One[model.Charge](ctx, r.stmts, findChargeByIDQuery, id)
}
func (r *ChargeRepository) List(ctx context.Context) ([]model.Charge, error) {
	return postgrex.Many[model.Charge](ctx, r.stmts, listChargesQuery)
}
func (r *ChargeRepository) Refund(ctx context.Context, id string, at time.Time) (*model.Charge, error) {
	return postgrex.One[model.Charge](ctx, r.stmts, refundChargeQuery, id, at)
}
