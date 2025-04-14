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

// LoanInquiry implements customer.CustomerRepository.
func (cr *CustomerRepository) LoanInquiry(customerId uuid.UUID) (*dcustomer.InquiryResponse, *exception.Exception) {
	linq, err := cr.Client.Inquiries.Create().SetCustomerID(customerId).Save(context.Background())
	if err != nil {
		return nil, exception.InternalServerError("Error creating inquiry", err)
	}
	log.Println("inquiry :> ", linq)
	return &dcustomer.InquiryResponse{
		Msg: "Inquiry created successfully",
	}, nil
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
			HasAccount:                  c.Edges.CreditScore.HasAccount,
			IsLoanCustomer:              c.Edges.CreditScore.IsLoanCustomer,
			HasRenewedId:                c.Edges.CreditScore.HasRenewedID,
			HasOwnSimCard:               c.Edges.CreditScore.HasOwnSimCard,
			AgeAbove18:                  c.Edges.CreditScore.AgeAbove18,
		},
	}
}

// func (cr *CustomerRepository) CreateCustomer(customer *dcustomer.Entity) (*dcustomer.Entity, *exception.Exception) {

// CreateCustomer implements customer.CustomerRepository.
func (cr *CustomerRepository) CreateCustomer(customer *dcustomer.CreateCustomerRequest) (*dcustomer.Entity, *exception.Exception) {
	// create a transaction
	tx, err := cr.Client.Tx(context.Background())
	if err != nil {
		return nil, exception.InternalServerError("server has encountered some issues, please try again later", err)
	}
	defer func() {
		if err != nil {
			if rerr := tx.Rollback(); rerr != nil {
				log.Println("failed to rollback transaction", rerr)
			}
		}
	}()
	// c, err := cr.Client.Customer.Create().
	// 	SetFirstName(customer.FirstName).
	// 	SetMiddleName(customer.MiddleName).
	// 	SetLastName(customer.LastName).
	// 	SetBirthDate(customer.BirthDate.Time).
	// 	SetPhoneNumber(customer.PhoneNumer).
	// 	Save(context.Background())
	// if err != nil {
	// 	return nil, exception.InternalServerError("server has encountered some issues, please try again later", err)
	// }
	// return toDomainCustomer(c), nil
	c, err := tx.Customer.Create().
		SetFirstName(customer.FirstName).
		SetMiddleName(customer.MiddleName).
		SetLastName(customer.LastName).
		SetBirthDate(customer.BirthDate.Time).
		SetPhoneNumber(customer.PhoneNumer).
		Save(context.Background())
	if err != nil {
		return nil, exception.InternalServerError("server has encountered some issues, please try again later", err)
	}
	log.Println("got past creating customer....")
	cs, err := tx.CreditScore.Create().
		SetCustomerID(c.ID).
		SetPaymentHistory(0).
		SetCreditUtilization(0).
		SetRecentCreditInquiries(0).
		SetLengthOfCreditHistory(0).
		SetHasAccount(customer.HasAccount).
		SetHasRenewedID(customer.HasRenewedId).
		SetHasOwnSimCard(customer.HasOwnSimCard).
		SetIsLoanCustomer(customer.IsLoanCustomer).
		SetAgeAbove18(customer.AgeAbove18).
		SetValue(300).Save(context.Background())
	if err != nil {
		log.Println("error creating credit score", err)
		return nil, exception.InternalServerError("server has encountered some issues, please try again later", err)
	}
	log.Println("credit score has been initialized :>> ", cs)
	if err := tx.Commit(); err != nil {
		return nil, exception.InternalServerError("server has encountered some issues, please try again later", err)
	}
	c.Edges.CreditScore = cs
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
