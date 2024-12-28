package customer

import "credit_svc/pkg/exception"

type CustomerRepository interface {
	CreateCustomer(customer *Entity) (*Entity, *exception.Exception)
	GetCustomer(userId string) (*Entity, error)
	UpdateCustomer(customer *Entity) (*Entity, error)
}
