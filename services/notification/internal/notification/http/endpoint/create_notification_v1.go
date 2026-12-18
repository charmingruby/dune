package endpoint

import (
	"encoding/json"
	"io"
	"net/http"
	"regexp"
	"strings"

	"github.com/charmingruby/dune/services/notification/internal/notification/model"
)

var uuid = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

func (e *Endpoint) CreateNotificationV1(w http.ResponseWriter, r *http.Request) {
	var in struct {
		TicketID   string `json:"ticket_id"`
		CustomerID string `json:"customer_id"`
		Code       string `json:"code"`
		Message    string `json:"message"`
	}
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	d.DisallowUnknownFields()
	err := d.Decode(&in)
	if err != nil || d.Decode(new(any)) != io.EOF || !uuid.MatchString(in.TicketID) ||
		!uuid.MatchString(in.CustomerID) ||
		strings.TrimSpace(in.Code) == "" ||
		strings.TrimSpace(in.Message) == "" {
		writeError(w, 400, "invalid_request")
		return
	}
	n, created, err := e.uc.Create(
		r.Context(),
		model.Notification{TicketID: in.TicketID, CustomerID: in.CustomerID, Code: in.Code, Message: in.Message},
	)
	if err != nil {
		handleError(w, err)
		return
	}
	status := 200
	if created {
		status = 201
	}
	write(w, status, n)
}
