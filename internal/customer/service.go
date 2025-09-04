package customer

import (
	"credit_svc/pkg/exception"
	"log"

	"github.com/google/uuid"
)

type Service interface {
	CreateCustomer(req CreateCustomerRequest) (*CreateCustomerResponse, *exception.Exception)
	UpdateCustomer(req UpdateCustomerRequest) (*UpdateCustomerResponse, *exception.Exception)
	GetCustomerByPhoneNumber(phoneNumber string) (*GetCustomerResponse, *exception.Exception)
	GetCustomer(userId uuid.UUID) (*GetCustomerResponse, *exception.Exception)
	LoanInquiry(customerId uuid.UUID) (*InquiryResponse, *exception.Exception)
	// GetCustomerAccount(userId uuid.UUID, accId uuid.UUID) (*GetCustomerResponse, *exception.Exception)
}

type ServiceImpl struct {
	CustomerRepository
}

// LoanInquiry implements Service.
func (s *ServiceImpl) LoanInquiry(customerId uuid.UUID) (*InquiryResponse, *exception.Exception) {
	return s.CustomerRepository.LoanInquiry(customerId)
}

// UpdateCustomer implements Service.
// Subtle: this method shadows the method (CustomerRepository).UpdateCustomer of ServiceImpl.CustomerRepository.
func (s *ServiceImpl) UpdateCustomer(req UpdateCustomerRequest) (*UpdateCustomerResponse, *exception.Exception) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	log.Println("[service] update customer..")
	cc, gerr := s.CustomerRepository.GetCustomer(req.Customer.ID)
	if gerr != nil {
		return nil, gerr
	}
	log.Print("updating customer :>> ", cc)
	c, uerr := s.CustomerRepository.UpdateCustomer(&req.Customer)
	if uerr != nil {
		log.Print("error updating customer :>> ", uerr.Detail)
		return nil, uerr
	}
	log.Println("updated customer :>> ", c)
	return &UpdateCustomerResponse{Customer: c}, nil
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

// func (s *ServiceImpl) CreateCustomer(req CreateCustomerRequest) (*CreateCustomerResponse, *exception.Exception) {
// 	log.Println("[service] create customer..")
// 	if err := req.Validate(); err != nil {
// 		return nil, err
// 	}
// 	_, err := s.CustomerRepository.GetCustomerByPhoneNumber(req.Customer.PhoneNumer)
// 	if err == nil {
// 		return nil, exception.InvalidRequest("customer with phone number already exists")
// 	}
// 	c, err := s.CustomerRepository.CreateCustomer(&req.Customer)
// 	if err != nil {
// 		log.Print("error creating customer :>> ", err.Detail)
// 		return nil, err
// 	}
// 	return &CreateCustomerResponse{Customer: c}, nil
// }

func (s *ServiceImpl) CreateCustomer(req CreateCustomerRequest) (*CreateCustomerResponse, *exception.Exception) {
	log.Println("[service] create customer..")
	// disabled validation to allow empty regisration for customers.
	// if err := req.Validate(); err != nil {
	// 	return nil, err
	// }
	// _, err := s.CustomerRepository.GetCustomerByPhoneNumber(req.PhoneNumer)
	// if err == nil {
	// 	return nil, exception.InvalidRequest("customer with phone number already exists")
	// }
	c, err := s.CustomerRepository.CreateCustomer(&req)
	if err != nil {
		log.Print("error creating customer :>> ", err.Detail)
		return nil, err
	}
	return &CreateCustomerResponse{Customer: c}, nil
}

func NewService(crepo CustomerRepository) Service {
	return &ServiceImpl{CustomerRepository: crepo}
}
