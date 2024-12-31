package postgres

import (
	"context"
	"credit_svc/adapters/database/ent"
	"credit_svc/adapters/database/ent/customer"
	"credit_svc/internal/account"
	dcustomer "credit_svc/internal/customer"
	"credit_svc/pkg/exception"
	"log"

	"github.com/google/uuid"
)

type CustomerRepository struct {
	Client *ent.Client
}

// GetCustomerByPhoneNumber implements customer.CustomerRepository.
func (cr *CustomerRepository) GetCustomerByPhoneNumber(phoneNumber string) (*dcustomer.Entity, *exception.Exception) {
	// fetch a customer by phone number and also include customer's accounts
	c, err := cr.Client.Customer.Query().Where(customer.PhoneNumber(phoneNumber)).WithAccounts().First(context.Background())
	if err != nil {
		if err.(*ent.NotFoundError) != nil {
			return nil, exception.NotFoundError("Customer not found")
		}
		return nil, exception.InternalServerError("Error getting customer", err)
	}
	return toDomainCustomer(c), nil
}

func toDomainCustomer(c *ent.Customer) *dcustomer.Entity {
	cacs := make([]account.Entity, 0)
	for _, ca := range c.Edges.Accounts {
		log.Println("account :> ", ca)
		cacs = append(cacs, account.Entity{
			AccountId:  ca.ID,
			Name:       ca.Name,
			CustomerId: c.ID,
		})
	}

	return &dcustomer.Entity{
		ID:         c.ID,
		FirstName:  c.FirstName,
		MiddleName: c.MiddleName,
		LastName:   c.LastName,
		BirthDate:  dcustomer.Date{Time: c.BirthDate},
		PhoneNumer: c.PhoneNumber,
		Accounts:   cacs,
	}
}

// CreateCustomer implements customer.CustomerRepository.
func (cr *CustomerRepository) CreateCustomer(customer *dcustomer.Entity) (*dcustomer.Entity, *exception.Exception) {
	c, err := cr.Client.Customer.Create().
		SetFirstName(customer.FirstName).
		SetMiddleName(customer.MiddleName).
		SetLastName(customer.LastName).
		SetBirthDate(customer.BirthDate.Time).
		SetPhoneNumber(customer.PhoneNumer).
		Save(context.Background())
	if err != nil {
		return nil, exception.InternalServerError("server has encountered some issues, please try again later", err)
	}
	return toDomainCustomer(c), nil
}

// GetCustomer implements customer.CustomerRepository.
func (cr *CustomerRepository) GetCustomer(userId uuid.UUID) (*dcustomer.Entity, *exception.Exception) {
	c, err := cr.Client.Customer.Get(context.Background(), userId)
	if err != nil {
		if err.(*ent.NotFoundError) != nil {
			return nil, exception.NotFoundError("Customer not found")
		}
		return nil, exception.InternalServerError("Error getting customer", err)
	}
	return toDomainCustomer(c), nil
}

// UpdateCustomer implements customer.CustomerRepository.
func (c *CustomerRepository) UpdateCustomer(customer *dcustomer.Entity) (*dcustomer.Entity, error) {
	panic("unimplemented")
}

func NewCustomerRepository(client *ent.Client) dcustomer.CustomerRepository {
	return &CustomerRepository{Client: client}
}
