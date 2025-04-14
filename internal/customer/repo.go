package customer

import (
	"credit_svc/pkg/exception"

	"github.com/google/uuid"
)

type CustomerRepository interface {
	// CreateCustomer(customer *Entity) (*Entity, *exception.Exception)
	CreateCustomer(customer *CreateCustomerRequest) (*Entity, *exception.Exception)
	GetCustomer(userId uuid.UUID) (*Entity, *exception.Exception)
	GetCustomerByPhoneNumber(phoneNumber string) (*Entity, *exception.Exception)
	UpdateCustomer(customer *Entity) (*Entity, *exception.Exception)
	LoanInquiry(customerId uuid.UUID) (*InquiryResponse, *exception.Exception)
}
