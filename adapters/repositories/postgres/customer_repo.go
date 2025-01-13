package postgres

import (
	"context"
	"credit_svc/adapters/database/ent"
	"credit_svc/adapters/database/ent/customer"
	"credit_svc/internal/account"
	creditscore "credit_svc/internal/credit_score"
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
	c, err := cr.Client.Customer.Query().Where(customer.PhoneNumber(phoneNumber)).WithAccounts().WithCreditScore().First(context.Background())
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
			Status:     account.AccountStatus(ca.Status),
		})
	}
	log.Println("customer accounts are :>> ", cacs)
	cscore := c.Edges.CreditScore
	if cscore == nil {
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

	return &dcustomer.Entity{
		ID:         c.ID,
		FirstName:  c.FirstName,
		MiddleName: c.MiddleName,
		LastName:   c.LastName,
		BirthDate:  dcustomer.Date{Time: c.BirthDate},
		PhoneNumer: c.PhoneNumber,
		Accounts:   cacs,
		CreditScore: creditscore.Entity{
			Id:                          c.Edges.CreditScore.ID,
			CustomerId:                  c.ID,
			PaymentHistoryWeight:        c.Edges.CreditScore.PaymentHistory,
			CreditUtilizationWeight:     c.Edges.CreditScore.CreditUtilization,
			LengthOfCreditHistoryWeight: c.Edges.CreditScore.LengthOfCreditHistory,
			TypesOfCreditAccountsWeight: c.Edges.CreditScore.TypesOfCreditAccounts,
			RecentCreditInquiriesWeight: c.Edges.CreditScore.RecentCreditInquiries,
			Value:                       c.Edges.CreditScore.Value,
		},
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
	// c, err := cr.Client.Customer.Get(context.Background(), userId)
	c, err := cr.Client.Customer.Query().Where(customer.IDEQ(userId)).WithAccounts().WithCreditScore().First(context.Background())
	if err != nil {
		if err.(*ent.NotFoundError) != nil {
			return nil, exception.NotFoundError("Customer not found")
		}
		return nil, exception.InternalServerError("Error getting customer", err)
	}
	return toDomainCustomer(c), nil
}

// UpdateCustomer implements customer.CustomerRepository.
func (cr *CustomerRepository) UpdateCustomer(customer *dcustomer.Entity) (*dcustomer.Entity, *exception.Exception) {
	c, err := cr.Client.Customer.UpdateOneID(customer.ID).
		SetFirstName(customer.FirstName).
		SetMiddleName(customer.MiddleName).
		SetLastName(customer.LastName).
		SetBirthDate(customer.BirthDate.Time).
		SetPhoneNumber(customer.PhoneNumer).
		Save(context.Background())
	if err != nil {
		return nil, exception.InternalServerError("server has encountered some issues, please try again later", err)
	}
	cs := toDomainCustomer(c)
	log.Println("updated customer :>> ", cs)
	return cs, nil
}

func NewCustomerRepository(client *ent.Client) dcustomer.CustomerRepository {
	return &CustomerRepository{Client: client}
}
