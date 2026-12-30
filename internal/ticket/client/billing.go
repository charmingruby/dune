package client

import (
	"context"

	"github.com/charmingruby/dune/pkg/api"
)

type Billing interface {
	Charge(context.Context, api.CreateChargeRequest) (*api.ChargeResponse, error)
}
