package api

import "time"

type CreateChargeRequest struct {
	TicketID    string `json:"ticket_id" validate:"required,uuid"`
	Currency    string `json:"currency" validate:"required,len=3,uppercase"`
	AmountCents int64  `json:"amount_cents" validate:"required,min=1"`
}

type RefundChargeRequest struct {
	ChargeID string `json:"charge_id" validate:"required,uuid"`
}

type ChargeResponse struct {
	ID          string    `json:"id"`
	TicketID    string    `json:"ticket_id"`
	AmountCents int64     `json:"amount_cents"`
	Currency    string    `json:"currency"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}
