package model

import "time"

type Notification struct {
	CreatedAt  time.Time `db:"created_at"`
	ID         string    `db:"id"`
	TicketID   string    `db:"ticket_id"`
	CustomerID string    `db:"customer_id"`
	Name       string    `db:"name"`
	Email      string    `db:"email"`
	Code       string    `db:"code"`
	Message    string    `db:"message"`
}
