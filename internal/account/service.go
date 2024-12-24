package account

import "credit_svc/pkg/exception"

type Service interface {
	CreateCustomerAccount(req CreateAccountRequest) (*CreateAccountResponse, *exception.Exception)
}

type ServiceImpl struct {
}

func (s *ServiceImpl) CreateCustomerAccount(req CreateAccountRequest) (*CreateAccountResponse, *exception.Exception) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	return nil, nil
}

func NewService() Service {
	return &ServiceImpl{}
}
