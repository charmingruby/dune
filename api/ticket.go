// Package api contains the HTTP request and response types shared by Dune services.
package api

type CreateTicketRequest struct {
	EventID    string `json:"event_id" validate:"required,uuid"`
	LotID      string `json:"lot_id" validate:"required,uuid"`
	CustomerID string `json:"customer_id" validate:"required,uuid"`
}

type Payment struct {
	ChargeID   string `json:"charge_id"`
	StateAtPay string `json:"state_at_pay"`
}

type Confirmation struct {
	Status string `json:"status"`
}

type TicketResponse struct {
	ID           string       `json:"id"`
	EventID      string       `json:"event_id"`
	LotID        string       `json:"lot_id"`
	CustomerID   string       `json:"customer_id"`
	Status       string       `json:"status"`
	PriceCents   int64        `json:"price_cents"`
	Currency     string       `json:"currency"`
	Code         *string      `json:"code"`
	Payment      *Payment     `json:"payment"`
	Confirmation Confirmation `json:"confirmation"`
}
