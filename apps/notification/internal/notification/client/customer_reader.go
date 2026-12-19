package client

import (
	"context"
	"errors"

	"github.com/chairmanruby/dune/pkg/api"
)

var ErrNotFound = errors.New("customer not found")
var ErrUpstream = errors.New("customer upstream failure")
var ErrUpstreamTimeout = errors.New("customer upstream timeout")

type CustomerReader interface {
	Read(context.Context, string) (*api.CustomerResponse, error)
}
