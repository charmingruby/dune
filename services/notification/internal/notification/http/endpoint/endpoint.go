package endpoint

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"regexp"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/charmingruby/dune/services/notification/internal/notification/client"
	"github.com/charmingruby/dune/services/notification/internal/notification/model"
	"github.com/charmingruby/dune/services/notification/internal/notification/usecase"
)

var uuid = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

func New(r chi.Router, u *usecase.Usecase) {
	r.Post("/v1/notifications", func(w http.ResponseWriter, r *http.Request) {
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
		n, created, err := u.Create(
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
	})
	r.Get("/v1/notifications", func(w http.ResponseWriter, r *http.Request) {
		n, err := u.List(r.Context())
		if err != nil {
			handleError(w, err)
			return
		}
		write(w, 200, n)
	})
}
func write(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func writeError(w http.ResponseWriter, status int, code string) {
	write(w, status, struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	}{code, http.StatusText(status)})
}
func handleError(w http.ResponseWriter, err error) {
	var timeout net.Error
	switch {
	case errors.Is(err, client.ErrNotFound):
		writeError(w, 404, "not_found")
	case errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &timeout) && timeout.Timeout()):
		writeError(w, 504, "upstream_failure")
	case errors.Is(err, client.ErrUpstream):
		writeError(w, 502, "upstream_failure")
	default:
		writeError(w, 500, "internal_error")
	}
}
