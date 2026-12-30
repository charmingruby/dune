package client

import (
	"context"

	"github.com/charmingruby/dune/pkg/api"
)

type ConfirmationRecorder interface {
	Register(context.Context, api.CreateNotificationRequest) error
}
