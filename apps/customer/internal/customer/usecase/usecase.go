package usecase

import "github.com/charmingruby/dune/apps/customer/internal/customer/repository"

type Usecase struct {
	customers *repository.CustomerRepository
}

func New(customers *repository.CustomerRepository) *Usecase { return &Usecase{customers: customers} }
