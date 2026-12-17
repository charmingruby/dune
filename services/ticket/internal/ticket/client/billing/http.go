package billing

import (
	"context"
	"errors"
	"net/http"
	"time"
	"uuid"

	"github.com/charmingruby/erebor/httpx"

	"github.com/charmingruby/dune/services/ticket/internal/ticket/client"
)

type HTTP struct {
	client *httpx.Client
	token  string
}

func NewHTTP(baseURL, token string) *HTTP {
	return &HTTP{
		client: httpx.NewClient(
			httpx.WithBaseURL(baseURL),
			httpx.WithHTTPClient(
				&http.Client{
					Timeout:       2 * time.Second,
					CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
				},
			),
		),
		token: token,
	}
}

func (b *HTTP) Charge(ctx context.Context, input client.ChargeInput) (*client.Charge, error) {
	charge, err := httpx.Do[client.Charge](
		ctx,
		b.client,
		httpx.Request{
			Method:         http.MethodPost,
			URL:            "/v1/charges",
			Body:           input,
			Headers:        http.Header{"Authorization": []string{"Bearer " + b.token}},
			ExpectedStatus: http.StatusOK,
		},
	)
	if err != nil {
		return nil, err
	}
	if _, err := uuid.Parse(charge.ID); err != nil {
		return nil, errors.New("invalid billing charge id")
	}
	if charge.ID == "" || charge.TicketID != input.TicketID || charge.AmountCents != input.AmountCents ||
		charge.Currency != input.Currency ||
		(charge.Status != "paid" && charge.Status != "refunded") {
		return nil, errors.New("invalid billing response")
	}

	return charge, nil
}
