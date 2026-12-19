package confirmation

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/charmingruby/erebor/httpx"

	"github.com/chairmanruby/dune/pkg/o11y/tracer"

	"github.com/chairmanruby/dune/pkg/api"
)

type HTTP struct{ client *httpx.Client }

func NewHTTP(baseURL string) *HTTP {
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
	}
}

func (n *HTTP) Register(ctx context.Context, input api.CreateNotificationRequest) error {
	result, err := httpx.Do[api.NotificationResponse](
		ctx,
		n.client,
		httpx.Request{Method: http.MethodPost, URL: "/v1/notifications", Body: input, ExpectedStatus: http.StatusOK},
	)
	if err != nil {
		return err
	}
	if result.ID == "" {
		return errors.New("invalid notification response")
	}

	return nil
}
