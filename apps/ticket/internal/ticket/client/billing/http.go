package billing

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/charmingruby/erebor/httpx"

	"github.com/chairmanruby/dune/pkg/o11y/tracer"

	"github.com/chairmanruby/dune/pkg/api"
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
					Transport:     tracer.Transport(http.DefaultTransport),
					CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
				},
			),
		),
		token: token,
	}
}

func (b *HTTP) Charge(ctx context.Context, input api.CreateChargeRequest) (*api.ChargeResponse, error) {
	charge, err := httpx.Do[api.ChargeResponse](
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
	if charge.ID == "" || charge.TicketID != input.TicketID || charge.AmountCents != input.AmountCents ||
		charge.Currency != input.Currency ||
		(charge.Status != "paid" && charge.Status != "refunded") {
		return nil, errors.New("invalid billing response")
	}

	return charge, nil
}
