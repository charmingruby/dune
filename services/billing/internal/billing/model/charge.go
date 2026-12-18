package model

import (
	"time"

	"github.com/google/uuid"
)

type ChargeStatus string

const (
	PaidStatus     ChargeStatus = "paid"
	RefundedStatus ChargeStatus = "refunded"
)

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

func NewCharge(input NewChargeInput) (*Charge, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	return &Charge{
		ID:          id.String(),
		CreatedAt:   now,
		UpdatedAt:   now,
		TicketID:    input.TicketID,
		AmountCents: input.AmountCents,
		Currency:    input.Currency,
		Status:      PaidStatus,
	}, nil
}

func (s ChargeStatus) Valid() bool {
	return s == PaidStatus || s == RefundedStatus
}
