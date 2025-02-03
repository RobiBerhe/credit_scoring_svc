package postgres

import (
	"context"
	"credit_svc/adapters/database/ent"
	"credit_svc/adapters/database/ent/account"
	"credit_svc/adapters/database/ent/customer"
	"credit_svc/adapters/database/ent/paymenthistory"
	daccount "credit_svc/internal/account"
	dcustomer "credit_svc/internal/customer"
	dpaymenthistory "credit_svc/internal/payment_history"
	"credit_svc/pkg/date"
	"credit_svc/pkg/exception"
	"log"

	"github.com/google/uuid"
)

type AccountRepository struct {
	Client             *ent.Client
	CustomerRepository dcustomer.CustomerRepository
}

// GetDistinctAccounts implements account.AccountRepository.
func (ar *AccountRepository) GetDistinctAccounts(customerId uuid.UUID) ([]string, *exception.Exception) {
	// we need to fetch a customers distinct accounts by their account names
	accs, err := ar.Client.Customer.Query().Where(customer.ID(customerId)).QueryAccounts().GroupBy(account.FieldName).Strings(context.Background())
	if err != nil {
		return nil, exception.InternalServerError("Error getting accounts", err)
	}
	log.Printf("accounts: %v", accs)
	return accs, nil
}

// GetAllAccounts implements account.AccountRepository.
func (ar *AccountRepository) GetAllAccounts(customerId uuid.UUID) ([]daccount.Entity, *exception.Exception) {
	accs, err := ar.Client.Customer.Query().Where(customer.ID(customerId)).QueryAccounts().All(context.Background())
	if err != nil {
		return nil, exception.InternalServerError("Error getting accounts", err)
	}
	var result []daccount.Entity
	for _, acc := range accs {
		result = append(result, *toDomainAccount(acc))
	}
	return result, nil
}

// GetAccountsByStatus implements account.AccountRepository.
func (ar *AccountRepository) GetAccountsByStatus(customerId uuid.UUID, status string) ([]*daccount.Entity, *exception.Exception) {
	log.Printf("getting accounts with customer id %v and status of %v", customerId, status)
	accs, err := ar.Client.Customer.Query().Where(customer.ID(customerId)).QueryAccounts().Where(account.StatusEQ(account.Status(status))).WithPaymentHistories().All(context.Background())
	if err != nil {
		return nil, exception.InternalServerError("Error getting accounts", err)
	}
	var result []*daccount.Entity
	for _, acc := range accs {
		result = append(result, toDomainAccount(acc))
	}
	return result, nil
}

// GetPaymentHistories implements account.AccountRepository.
func (ar *AccountRepository) GetPaymentHistories(accountId uuid.UUID) (*daccount.Entity, *exception.Exception) {
	acc, err := ar.getAccount(accountId)
	if err != nil {
		return nil, err
	}
	phs, qerr := acc.QueryPaymentHistories().All(context.Background())
	if qerr != nil {
		return nil, exception.InternalServerError("Error getting payment histories", err)
	}
	log.Println(phs)
	dacc := toDomainAccount(acc)
	for _, ph := range phs {
		dacc.PaymentHistories = append(dacc.PaymentHistories, *toDomainPaymentHistory(ph))
	}
	return dacc, nil
}

// MakePaymentHistory implements account.AccountRepository.
func (ar *AccountRepository) MakePaymentHistory(req *dpaymenthistory.MakePaymentHistoryRequest) (*daccount.Entity, *exception.Exception) {
	acc, err := ar.Client.Account.Query().Where(account.ID(req.AccountID)).First(context.Background())
	if err != nil {
		if err.(*ent.NotFoundError) != nil {
			return nil, exception.NotFoundError("Account not found")
		}
		return nil, exception.InternalServerError("Error getting account", err)
	}
	_, err = ar.Client.PaymentHistory.Create().
		SetStatus(paymenthistory.Status(req.Status)).
		SetDueDate(req.DueDate.Time).
		SetPaymentDate(req.PaymentDate.Time).
		SetAccount(acc).
		Save(context.Background())
	if err != nil {
		return nil, exception.InternalServerError("Error saving payment history", err)
	}
	return toDomainAccount(acc), nil
}

func toDomainAccount(a *ent.Account) *daccount.Entity {

	// return &daccount.Entity{
	// 	AccountId: a.ID,
	// 	Name:      a.Name,
	// 	Status:    daccount.AccountStatus(a.Status),
	// }
	if a.Edges.PaymentHistories == nil {
		return &daccount.Entity{
			AccountId:        a.ID,
			Name:             a.Name,
			CurrentBalance:   a.CurrentBalance,
			TotalCreditLimit: a.TotalCreditLimit,
			CreatedAt:        date.Date{Time: a.CreatedAt},
			Status:           daccount.AccountStatus(a.Status),
		}
	}
	paymentHistories := make([]dpaymenthistory.Entity, 0)
	for _, ph := range a.Edges.PaymentHistories {
		paymentHistories = append(paymentHistories, *toDomainPaymentHistory(ph))
	}
	return &daccount.Entity{
		AccountId:        a.ID,
		Name:             a.Name,
		Status:           daccount.AccountStatus(a.Status),
		PaymentHistories: paymentHistories,
	}
}

func toDomainPaymentHistory(ph *ent.PaymentHistory) *dpaymenthistory.Entity {
	return &dpaymenthistory.Entity{
		PaymentHistoryId: ph.ID,
		Status:           dpaymenthistory.PaymentStatus(ph.Status),
		DueDate:          ph.DueDate,
		PaymentDate:      ph.PaymentDate,
	}
}

// CreateAccount implements account.AccountRepository.
func (ar *AccountRepository) CreateAccount(account *daccount.Entity) (*daccount.Entity, *exception.Exception) {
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
		SetCurrentBalance(account.CurrentBalance).
		SetTotalCreditLimit(account.TotalCreditLimit).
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

func (ar *AccountRepository) getAccount(accountId uuid.UUID) (*ent.Account, *exception.Exception) {
	acc, err := ar.Client.Account.Query().Where(account.ID(accountId)).First(context.Background())
	if err != nil {
		if err.(*ent.NotFoundError) != nil {
			return nil, exception.NotFoundError("Account not found")
		}
		return nil, exception.InternalServerError("Error getting account", err)
	}
	return acc, nil
}

// GetAccount implements account.AccountRepository.
func (ar *AccountRepository) GetAccount(accountId uuid.UUID) (*daccount.Entity, *exception.Exception) {
	acc, err := ar.Client.Account.Query().Where(account.ID(accountId)).First(context.Background())
	if err != nil {
		if err.(*ent.NotFoundError) != nil {
			return nil, exception.NotFoundError("Account not found")
		}
		return nil, exception.InternalServerError("Error getting account", err)
	}
	return toDomainAccount(acc), nil
}

// UpdateAccount implements account.AccountRepository.
func (a *AccountRepository) UpdateAccount(acc *daccount.Entity) (*daccount.Entity, *exception.Exception) {
	ac, err := a.Client.Account.UpdateOneID(acc.AccountId).
		SetName(acc.Name).
		SetStatus(account.Status(acc.Status)).
		Save(context.Background())
	if err != nil {
		return nil, exception.InternalServerError("Error updating account", err)
	}
	return toDomainAccount(ac), nil
}

func NewAccountRepository(client *ent.Client, crepo dcustomer.CustomerRepository) daccount.AccountRepository {
	return &AccountRepository{Client: client, CustomerRepository: crepo}
}
