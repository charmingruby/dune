package repository

import (
	"context"

	"github.com/charmingruby/erebor/store/postgrex"

	"github.com/charmingruby/dune/internal/notification/model"
)

const findNotificationByTicketQuery = "find"
const listNotificationsQuery = "list"
const insertNotificationQuery = "insert"

var notificationQueries = map[string]string{
	findNotificationByTicketQuery: "SELECT * FROM notifications WHERE ticket_id=$1",
	listNotificationsQuery:        "SELECT * FROM notifications ORDER BY created_at, id",
	insertNotificationQuery:       "INSERT INTO notifications(ticket_id,customer_id,name,email,code,message) VALUES($1,$2,$3,$4,$5,$6) ON CONFLICT(ticket_id) DO NOTHING RETURNING *",
}

type NotificationRepository struct{ stmts *postgrex.Statements }

func NewNotificationRepository(db postgrex.Querier) (*NotificationRepository, error) {
	s, err := postgrex.Prepare(db, notificationQueries)
	if err != nil {
		return nil, err
	}
	return &NotificationRepository{s}, nil
}
func (r *NotificationRepository) Find(ctx context.Context, id string) (*model.Notification, error) {
	return postgrex.One[model.Notification](ctx, r.stmts, findNotificationByTicketQuery, id)
}
func (r *NotificationRepository) List(ctx context.Context) ([]model.Notification, error) {
	return postgrex.Many[model.Notification](ctx, r.stmts, listNotificationsQuery)
}
func (r *NotificationRepository) Insert(ctx context.Context, n model.Notification) (*model.Notification, error) {
	return postgrex.One[model.Notification](
		ctx,
		r.stmts,
		insertNotificationQuery,
		n.TicketID,
		n.CustomerID,
		n.Name,
		n.Email,
		n.Code,
		n.Message,
	)
}
