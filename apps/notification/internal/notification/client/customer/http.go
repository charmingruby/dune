package customer

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/charmingruby/erebor/httpx"

	"github.com/chairmanruby/dune/pkg/o11y/tracer"

	"github.com/chairmanruby/dune/pkg/api"

	"github.com/charmingruby/dune/apps/notification/internal/notification/client"
)

type HTTP struct{ client *httpx.Client }

func New(base string) *HTTP {
	return &HTTP{
		httpx.NewClient(
			httpx.WithBaseURL(base),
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
func (h *HTTP) Read(ctx context.Context, id string) (*api.CustomerResponse, error) {
	c, err := httpx.Do[api.CustomerResponse](
		ctx,
		h.client,
		httpx.Request{Method: http.MethodGet, URL: "/v1/customers/" + id, ExpectedStatus: 200},
	)
	if err != nil {
		var timeout interface{ Timeout() bool }
		if errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &timeout) && timeout.Timeout()) {
			return nil, fmt.Errorf("%w: %w", client.ErrUpstreamTimeout, err)
		}
		if errors.Is(err, httpx.ErrUnexpectedStatusCode) &&
			strings.HasPrefix(err.Error(), "unexpected status code: got 404,") {
			return nil, client.ErrNotFound
		}
		return nil, fmt.Errorf("%w: %w", client.ErrUpstream, err)
	}
	if c == nil || strings.TrimSpace(c.Name) == "" || strings.TrimSpace(c.Email) == "" {
		return nil, client.ErrUpstream
	}
	return c, nil
}
