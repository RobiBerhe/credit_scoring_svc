package postgres

import (
	"context"
	"credit_svc/adapters/database/ent"
	"credit_svc/internal/customer"
	"credit_svc/pkg/exception"
)

type CustomerRepository struct {
	Client *ent.Client
}

func toDomainCustomer(c *ent.Customer) *customer.Entity {
	return &customer.Entity{
		ID:         c.ID.String(),
		FirstName:  c.FirstName,
		MiddleName: c.MiddleName,
		LastName:   c.LastName,
		BirthDate:  customer.Date{Time: c.BirthDate},
		PhoneNumer: c.PhoneNumber,
	}
}

// CreateCustomer implements customer.CustomerRepository.
func (cr *CustomerRepository) CreateCustomer(customer *customer.Entity) (*customer.Entity, *exception.Exception) {
	c, err := cr.Client.Customer.Create().
		SetFirstName(customer.FirstName).
		SetMiddleName(customer.MiddleName).
		SetLastName(customer.LastName).
		SetBirthDate(customer.BirthDate.Time).
		SetPhoneNumber(customer.PhoneNumer).
		Save(context.Background())
	if err != nil {
		return nil, exception.InternalServerError(err.Error())
	}
	return toDomainCustomer(c), nil
}

// GetCustomer implements customer.CustomerRepository.
func (c *CustomerRepository) GetCustomer(userId string) (*customer.Entity, error) {
	panic("unimplemented")
}

// UpdateCustomer implements customer.CustomerRepository.
func (c *CustomerRepository) UpdateCustomer(customer *customer.Entity) (*customer.Entity, error) {
	panic("unimplemented")
}

func NewCustomerRepository(client *ent.Client) customer.CustomerRepository {
	return &CustomerRepository{Client: client}
}
