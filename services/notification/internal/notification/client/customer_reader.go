package client

import (
	"context"
	"errors"
)

var ErrNotFound = errors.New("customer not found")
var ErrUpstream = errors.New("customer upstream failure")
var ErrUpstreamTimeout = errors.New("customer upstream timeout")

type Customer struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}
type CustomerReader interface {
	Read(context.Context, string) (*Customer, error)
}
