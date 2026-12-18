package usecase

import (
	"errors"
	"fmt"

	"github.com/charmingruby/dune/services/billing/internal/billing/repository"
)

var (
	ErrNotFound = errors.New("charge not found")
	ErrConflict = errors.New("charge already refunded")
	ErrInternal = errors.New("billing operation failed")
)

type Usecase struct{ repo *repository.ChargeRepository }

func New(repo *repository.ChargeRepository) *Usecase { return &Usecase{repo: repo} }

func internalError(operation string, err error) error {
	return fmt.Errorf("%w: %s: %w", ErrInternal, operation, err)
}
