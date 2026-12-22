package repository

import (
	"context"

	"github.com/charmingruby/erebor/store/postgrex"

	"github.com/charmingruby/dune/apps/notification/internal/notification/model"
)

const find = "find"
const list = "list"
const insert = "insert"

var queries = map[string]string{
	find:   "SELECT * FROM notifications WHERE ticket_id=$1",
	list:   "SELECT * FROM notifications ORDER BY created_at, id",
	insert: "INSERT INTO notifications(ticket_id,customer_id,name,email,code,message) VALUES($1,$2,$3,$4,$5,$6) ON CONFLICT(ticket_id) DO NOTHING RETURNING *",
}

type NotificationRepository struct{ stmts *postgrex.Statements }

func NewNotificationRepository(db postgrex.Querier) (*NotificationRepository, error) {
	s, err := postgrex.Prepare(db, queries)
	if err != nil {
		return nil, err
	}
	return &NotificationRepository{s}, nil
}
func (r *NotificationRepository) Find(ctx context.Context, id string) (*model.Notification, error) {
	return postgrex.One[model.Notification](ctx, r.stmts, find, id)
}
func (r *NotificationRepository) List(ctx context.Context) ([]model.Notification, error) {
	return postgrex.Many[model.Notification](ctx, r.stmts, list)
}
func (r *NotificationRepository) Insert(ctx context.Context, n model.Notification) (*model.Notification, error) {
	return postgrex.One[model.Notification](
		ctx,
		r.stmts,
		insert,
		n.TicketID,
		n.CustomerID,
		n.Name,
		n.Email,
		n.Code,
		n.Message,
	)
}
