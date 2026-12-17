package confirmation

import (
	"context"
	"errors"
	"net/http"
	"time"
	"uuid"

	"github.com/charmingruby/erebor/httpx"

	"github.com/charmingruby/dune/services/ticket/internal/ticket/client"
)

type HTTP struct{ client *httpx.Client }

func NewHTTP(baseURL string) *HTTP {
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
	}
}

func (n *HTTP) Register(ctx context.Context, input client.ConfirmationInput) error {
	result, err := httpx.Do[struct {
		ID string `json:"id"`
	}](ctx, n.client, httpx.Request{Method: http.MethodPost, URL: "/v1/notifications", Body: input, ExpectedStatus: http.StatusOK})
	if err != nil {
		return err
	}
	if _, err := uuid.Parse(result.ID); err != nil {
		return errors.New("invalid notification id")
	}
	if result.ID == "" {
		return errors.New("invalid notification response")
	}

	return nil
}
