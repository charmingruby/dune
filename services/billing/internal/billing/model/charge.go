package model

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

type ChargeStatus string

const (
	PaidStatus     ChargeStatus = "paid"
	RefundedStatus ChargeStatus = "refunded"
)

var ErrInvalidChargeStatus = errors.New("invalid charge status")

type Charge struct {
	CreatedAt   time.Time    `db:"created_at"   json:"created_at"`
	UpdatedAt   time.Time    `db:"updated_at"   json:"-"`
	TicketID    string       `db:"ticket_id"    json:"ticket_id"`
	Currency    string       `db:"currency"     json:"currency"`
	Status      ChargeStatus `db:"status"       json:"status"`
	ID          string       `db:"id"           json:"id"`
	AmountCents int64        `db:"amount_cents" json:"amount_cents"`
}

type NewChargeInput struct {
	TicketID    string
	Currency    string
	AmountCents int64
}

func NewCharge(input NewChargeInput) *Charge {
	now := time.Now().UTC()
	return &Charge{
		ID:          uuid.NewString(),
		CreatedAt:   now,
		UpdatedAt:   now,
		TicketID:    input.TicketID,
		AmountCents: input.AmountCents,
		Currency:    input.Currency,
		Status:      PaidStatus,
	}
}

func (c *Charge) Refund() error {
	if c.Status != PaidStatus {
		return ErrInvalidChargeStatus
	}

	c.Status = RefundedStatus
	c.UpdatedAt = time.Now().UTC()

	return nil
}

var _ = time.Time{}
