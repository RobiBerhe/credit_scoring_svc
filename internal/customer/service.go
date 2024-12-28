package customer

import "credit_svc/pkg/exception"

type Service interface {
	CreateCustomer(req CreateCustomerRequest) (*CreateCustomerResponse, *exception.Exception)
}

type ServiceImpl struct {
	CustomerRepository
}

func (s *ServiceImpl) CreateCustomer(req CreateCustomerRequest) (*CreateCustomerResponse, *exception.Exception) {

	if err := req.Validate(); err != nil {
		return nil, err
	}
	c, err := s.CustomerRepository.CreateCustomer(&req.Customer)
	if err != nil {
		return nil, err
	}
	return &CreateCustomerResponse{Customer: c}, nil
}

func NewService(crepo CustomerRepository) Service {
	return &ServiceImpl{CustomerRepository: crepo}
}
