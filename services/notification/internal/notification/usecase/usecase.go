package usecase

import (
	"errors"
	"fmt"

	"github.com/charmingruby/dune/services/notification/internal/notification/client"
	"github.com/charmingruby/dune/services/notification/internal/notification/repository"
)

var (
	ErrInternal         = errors.New("notification operation failed")
	ErrCustomerNotFound = errors.New("customer not found")
	ErrUpstream         = errors.New("customer upstream failure")
	ErrUpstreamTimeout  = errors.New("customer upstream timeout")
)

type Usecase struct {
	repo      *repository.NotificationRepository
	customers client.CustomerReader
}

func New(r *repository.NotificationRepository, c client.CustomerReader) *Usecase {
	return &Usecase{r, c}
}

func internalError(operation string, err error) error {
	return fmt.Errorf("%w: %s: %w", ErrInternal, operation, err)
}

func mapCustomerError(err error) error {
	switch {
	case errors.Is(err, client.ErrNotFound):
		return ErrCustomerNotFound
	case errors.Is(err, client.ErrUpstreamTimeout):
		return ErrUpstreamTimeout
	case errors.Is(err, client.ErrUpstream):
		return ErrUpstream
	default:
		return internalError("read customer", err)
	}
}
