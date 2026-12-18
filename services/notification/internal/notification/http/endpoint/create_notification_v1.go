package endpoint

import (
	jsonv2 "encoding/json/v2"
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

func (r *CreateNotificationV1Request) UnmarshalJSON(data []byte) error {
	type payload CreateNotificationV1Request
	return jsonv2.Unmarshal(data, (*payload)(r), jsonv2.RejectUnknownMembers(true))
}

type parseResponseWriter struct {
	http.ResponseWriter
	status int
}

func (w *parseResponseWriter) WriteHeader(status int) { w.status = status }

func (w *parseResponseWriter) Write(body []byte) (int, error) {
	if w.status >= http.StatusBadRequest {
		writeError(w.ResponseWriter, w.status, "invalid_request")
		return len(body), nil
	}
	w.ResponseWriter.WriteHeader(w.status)
	return w.ResponseWriter.Write(body)
}

func (e *Endpoint) CreateNotificationV1(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	request, err := httpx.ParseRequest[CreateNotificationV1Request](&parseResponseWriter{ResponseWriter: w}, r)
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
