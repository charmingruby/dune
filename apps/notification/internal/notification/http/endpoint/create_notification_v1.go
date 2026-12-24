package endpoint

import (
	"net/http"
	"strings"

	"github.com/charmingruby/erebor/httpx"

	"github.com/chairmanruby/dune/pkg/api"

	"github.com/charmingruby/dune/apps/notification/internal/notification/usecase"
)

func (e *Endpoint) CreateNotificationV1(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	request, err := httpx.ParseRequest[api.CreateNotificationRequest](w, r)
	if err != nil {
		return
	}

	if strings.TrimSpace(request.Code) == "" || strings.TrimSpace(request.Message) == "" {
		httpx.WriteErrorResponse(w, http.StatusBadRequest, httpx.ErrorResponse{Message: "Bad Request"})
		return
	}

	n, err := e.uc.CreateNotification(
		r.Context(),
		usecase.CreateNotificationInput{
			TicketID:   request.TicketID,
			CustomerID: request.CustomerID,
			Code:       request.Code,
			Message:    request.Message,
		},
	)
	if err != nil {
		handleError(w, err)
		return
	}

	httpx.WriteOKResponse(w, api.NotificationResponse{
		ID:         n.ID,
		TicketID:   n.TicketID,
		CustomerID: n.CustomerID,
		Name:       n.Name,
		Email:      n.Email,
		Code:       n.Code,
		Message:    n.Message,
		CreatedAt:  n.CreatedAt,
	})
}
