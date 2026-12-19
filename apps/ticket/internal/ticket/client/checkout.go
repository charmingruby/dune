package client

import (
	"context"

	"github.com/chairmanruby/dune/pkg/api"
)

type Billing interface {
	Charge(context.Context, api.CreateChargeRequest) (*api.ChargeResponse, error)
}

type ConfirmationRecorder interface {
	Register(context.Context, api.CreateNotificationRequest) error
}
