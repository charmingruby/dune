package endpoint

import (
	"net/http"

	"github.com/charmingruby/erebor/httpx"

	"github.com/chairmanruby/dune/pkg/api"
)

func (e *Endpoint) ListNotificationsV1(w http.ResponseWriter, r *http.Request) {
	n, err := e.uc.ListNotifications(r.Context())
	if err != nil {
		handleError(w, err)
		return
	}

	responses := make([]api.NotificationResponse, 0, len(n))
	for i := range n {
		responses = append(responses, api.NotificationResponse{
			ID:         n[i].ID,
			TicketID:   n[i].TicketID,
			CustomerID: n[i].CustomerID,
			Name:       n[i].Name,
			Email:      n[i].Email,
			Code:       n[i].Code,
			Message:    n[i].Message,
			CreatedAt:  n[i].CreatedAt,
		})
	}
	httpx.WriteOKResponse(w, responses)
}
