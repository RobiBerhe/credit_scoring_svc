package postgres

import (
	"context"
	"credit_svc/adapters/database/ent"
	"credit_svc/internal/account"
	"credit_svc/internal/customer"
	"credit_svc/pkg/exception"
	"log"
)

type AccountRepository struct {
	Client             *ent.Client
	CustomerRepository customer.CustomerRepository
}

// MakePaymentHisotry implements account.AccountRepository.
func (ar *AccountRepository) MakePaymentHisotry(req *account.MakePaymentHistoryRequest) (*account.Entity, *exception.Exception) {
	panic("unimplemented")
}

func toDomainAccount(a *ent.Account) *account.Entity {
	return &account.Entity{
		AccountId: a.ID,
		Name:      a.Name,
		Status:    account.AccountStatus(a.Status),
	}
}

// CreateAccount implements account.AccountRepository.
func (ar *AccountRepository) CreateAccount(account *account.Entity) (*account.Entity, *exception.Exception) {
	// customerEntity, err := ar.CustomerRepository.GetCustomer(account.CustomerId)
	// if err != nil {
	// 	// if err.Type == exception.ErrNotFound {
	// 	// 	log.Println("customer not found", err)
	// 	// 	return nil, err
	// 	// }
	// 	// return nil, exception.InternalServerError("Error getting customer", err)
	// 	return nil, err
	// }
	// create a transaction
	tx, err := ar.Client.Tx(context.Background())
	if err != nil {
		return nil, exception.InternalServerError("Error creating transaction", err)
	}
	defer func() {
		if err != nil {
			if rerr := tx.Rollback(); rerr != nil {
				log.Println("Error rolling back transaction", rerr)
			}

		}
	}()

	customer, gerr := tx.Customer.Get(context.Background(), account.CustomerId)
	if gerr != nil {
		if gerr.(*ent.NotFoundError) != nil {
			return nil, exception.NotFoundError("Customer not found")
		}
		return nil, exception.InternalServerError("Error getting customer", gerr)
	}
	log.Println("customer :> ", customer)
	acc, cerr := tx.Account.Create().
		SetName(account.Name).
		SetCustomer(customer).
		Save(context.Background())
	if cerr != nil {
		return nil, exception.InternalServerError("Error saving account", cerr)
	}
	log.Println("Account created :> ", acc)
	c, err := customer.Update().AddAccountIDs(acc.ID).Save(context.Background())
	if err != nil {
		return nil, exception.InternalServerError("Error saving account", err)
	}
	log.Println("Customer updated :> ", c)
	if cerr := tx.Commit(); cerr != nil {
		return nil, exception.InternalServerError("Error committing transaction", cerr)
	}

	return toDomainAccount(acc), nil

}

// GetAccount implements account.AccountRepository.
func (a *AccountRepository) GetAccount(accountId string) (*account.Entity, *exception.Exception) {
	panic("unimplemented")
}

// UpdateAccount implements account.AccountRepository.
func (a *AccountRepository) UpdateAccount(account *account.Entity) (*account.Entity, *exception.Exception) {
	panic("unimplemented")
}

func NewAccountRepository(client *ent.Client, crepo customer.CustomerRepository) account.AccountRepository {
	return &AccountRepository{Client: client, CustomerRepository: crepo}
}
