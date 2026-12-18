package endpoint

import (
	"net/http"
	"strings"

	"github.com/charmingruby/erebor/httpx"

	"github.com/charmingruby/dune/services/notification/internal/notification/usecase"
)

type CreateNotificationV1Request struct {
	TicketID   string `json:"ticket_id"   validate:"required,uuid"`
	CustomerID string `json:"customer_id" validate:"required,uuid"`
	Code       string `json:"code"        validate:"required,min=1"`
	Message    string `json:"message"     validate:"required,min=1"`
}

func (e *Endpoint) CreateNotificationV1(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	request, err := httpx.ParseRequest[CreateNotificationV1Request](w, r)
	if err != nil {
		return
	}

	if strings.TrimSpace(request.Code) == "" || strings.TrimSpace(request.Message) == "" {
		writeError(w, http.StatusBadRequest, "invalid_request")
		return
	}

	n, _, err := e.uc.Create(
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

	httpx.WriteOKResponse(w, n)
}
