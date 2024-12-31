package account

import "credit_svc/pkg/exception"

type Service interface {
	CreateCustomerAccount(req CreateAccountRequest) (*CreateAccountResponse, *exception.Exception)
}

type ServiceImpl struct {
	AccountRepository
}

func (s *ServiceImpl) CreateCustomerAccount(req CreateAccountRequest) (*CreateAccountResponse, *exception.Exception) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	acc, err := s.AccountRepository.CreateAccount(&req.Account)
	if err != nil {
		return nil, err
	}
	return &CreateAccountResponse{Account: acc}, nil
}

func NewService(arepo AccountRepository) Service {
	return &ServiceImpl{AccountRepository: arepo}
}
