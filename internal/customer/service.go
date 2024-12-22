package customer

import "credit_svc/pkg/exception"

type Service interface {
	CreateCustomer(req CreateCustomerRequest) (*CreateCustomerResponse, *exception.Exception)
}

type ServiceImpl struct {
}

func (s *ServiceImpl) CreateCustomer(req CreateCustomerRequest) (*CreateCustomerResponse, *exception.Exception) {

	if err := req.Validate(); err != nil {
		return nil, err
	}

	return &CreateCustomerResponse{Customer: req.Customer}, nil
}

func NewService() Service {
	return &ServiceImpl{}
}
