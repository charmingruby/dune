package model

import "time"

type Notification struct {
	CreatedAt  time.Time `db:"created_at"  json:"created_at"`
	ID         string    `db:"id"          json:"id"`
	TicketID   string    `db:"ticket_id"   json:"ticket_id"`
	CustomerID string    `db:"customer_id" json:"customer_id"`
	Name       string    `db:"name"        json:"name"`
	Email      string    `db:"email"       json:"email"`
	Code       string    `db:"code"        json:"code"`
	Message    string    `db:"message"     json:"message"`
}
