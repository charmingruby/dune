package client

import "context"

type ChargeInput struct {
	TicketID    string `json:"ticket_id"`
	Currency    string `json:"currency"`
	AmountCents int64  `json:"amount_cents"`
}

type Charge struct {
	ID          string `json:"id"`
	TicketID    string `json:"ticket_id"`
	Currency    string `json:"currency"`
	Status      string `json:"status"`
	AmountCents int64  `json:"amount_cents"`
}

type Billing interface {
	Charge(context.Context, ChargeInput) (*Charge, error)
}

type ConfirmationInput struct {
	TicketID   string `json:"ticket_id"`
	CustomerID string `json:"customer_id"`
	Code       string `json:"code"`
	Message    string `json:"message"`
}

type ConfirmationRecorder interface {
	Register(context.Context, ConfirmationInput) error
}
