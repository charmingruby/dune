package usecase

import "github.com/charmingruby/dune/services/billing/internal/billing/repository"

type Usecase struct{ repo *repository.ChargeRepository }

func New(repo *repository.ChargeRepository) *Usecase { return &Usecase{repo: repo} }
