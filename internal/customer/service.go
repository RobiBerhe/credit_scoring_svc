package customer

import (
	"credit_svc/pkg/exception"
	"log"

	"github.com/google/uuid"
)

type Service interface {
	CreateCustomer(req CreateCustomerRequest) (*CreateCustomerResponse, *exception.Exception)
	GetCustomerByPhoneNumber(phoneNumber string) (*GetCustomerResponse, *exception.Exception)
	GetCustomer(userId uuid.UUID) (*GetCustomerResponse, *exception.Exception)
}

type ServiceImpl struct {
	CustomerRepository
}

// GetCustomer implements Service.
// Subtle: this method shadows the method (CustomerRepository).GetCustomer of ServiceImpl.CustomerRepository.
func (s *ServiceImpl) GetCustomer(userId uuid.UUID) (*GetCustomerResponse, *exception.Exception) {
	c, err := s.CustomerRepository.GetCustomer(userId)
	if err != nil {
		return nil, err
	}
	return &GetCustomerResponse{Customer: c}, nil
}

// GetCustomerByPhoneNumber implements Service.
// Subtle: this method shadows the method (CustomerRepository).GetCustomerByPhoneNumber of ServiceImpl.CustomerRepository.
func (s *ServiceImpl) GetCustomerByPhoneNumber(phoneNumber string) (*GetCustomerResponse, *exception.Exception) {
	c, err := s.CustomerRepository.GetCustomerByPhoneNumber(phoneNumber)
	if err != nil {
		return nil, err
	}
	return &GetCustomerResponse{Customer: c}, nil
}

func (s *ServiceImpl) CreateCustomer(req CreateCustomerRequest) (*CreateCustomerResponse, *exception.Exception) {

	if err := req.Validate(); err != nil {
		return nil, err
	}
	_, err := s.CustomerRepository.GetCustomerByPhoneNumber(req.Customer.PhoneNumer)
	if err == nil {
		return nil, exception.InvalidRequest("customer with phone number already exists")
	}
	c, err := s.CustomerRepository.CreateCustomer(&req.Customer)
	if err != nil {
		log.Print("error creating customer :>> ", err.Detail)
		return nil, err
	}
	return &CreateCustomerResponse{Customer: c}, nil
}

func NewService(crepo CustomerRepository) Service {
	return &ServiceImpl{CustomerRepository: crepo}
}
