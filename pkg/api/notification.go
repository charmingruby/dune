package api

import "time"

type CreateNotificationRequest struct {
	TicketID   string `json:"ticket_id" validate:"required,uuid"`
	CustomerID string `json:"customer_id" validate:"required,uuid"`
	Code       string `json:"code" validate:"required,min=1"`
	Message    string `json:"message" validate:"required,min=1"`
}

type NotificationResponse struct {
	ID         string    `json:"id"`
	TicketID   string    `json:"ticket_id"`
	CustomerID string    `json:"customer_id"`
	Name       string    `json:"name"`
	Email      string    `json:"email"`
	Code       string    `json:"code"`
	Message    string    `json:"message"`
	CreatedAt  time.Time `json:"created_at"`
}
