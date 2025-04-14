package postgres

import (
	"context"
	"credit_svc/adapters/database/ent"
	"credit_svc/adapters/database/ent/creditscore"
	"credit_svc/adapters/database/ent/customer"
	daccount "credit_svc/internal/account"
	dcreditscore "credit_svc/internal/credit_score"
	"credit_svc/pkg/exception"
	"log"

	"github.com/google/uuid"
)

type CreditScoreRepository struct {
	Client      *ent.Client
	AccountRepo daccount.AccountRepository
}

// UpdateValue implements creditscore.CreditScoreRepository.
func (c *CreditScoreRepository) UpdateValue(customerId uuid.UUID, value int) (*dcreditscore.Entity, *exception.Exception) {
	cs, err := c.Client.CreditScore.Query().Where(creditscore.HasCustomerWith(customer.ID(customerId))).WithCustomer().First(context.Background())
	if err != nil {
		if err.(*ent.NotFoundError) != nil {
			return nil, exception.NotFoundError("credit score not found")
		}
	}
	cs, err = cs.Update().SetValue(value).Save(context.Background())
	if err != nil {
		return nil, exception.InternalServerError("couldn't update credit score", err)
	}
	return c.toEntity(cs), nil
}

// GetWithCustomerId implements creditscore.CreditScoreRepository.
func (c *CreditScoreRepository) GetWithCustomerId(customerId uuid.UUID) (*dcreditscore.Entity, *exception.Exception) {
	cs, err := c.Client.CreditScore.Query().Where(creditscore.HasCustomerWith(customer.ID(customerId))).WithCustomer().First(context.Background())
	if err != nil {
		if err.(*ent.NotFoundError) != nil {
			return nil, exception.NotFoundError("credit score not found")
		}
		return nil, exception.InternalServerError("couldn't get credit score", err)
	}
	return &dcreditscore.Entity{
		Id: cs.ID,
		// CustomerId: cs.Edges.Customer.ID,
		Value:                       cs.Value,
		PaymentHistoryWeight:        cs.PaymentHistory,
		CreditUtilizationWeight:     cs.CreditUtilization,
		LengthOfCreditHistoryWeight: cs.LengthOfCreditHistory,
		TypesOfCreditAccountsWeight: cs.TypesOfCreditAccounts,
		RecentCreditInquiriesWeight: cs.RecentCreditInquiries,
		CustomerId:                  cs.Edges.Customer.ID,
		HasAccount:                  cs.HasAccount,
		IsLoanCustomer:              cs.IsLoanCustomer,
		HasRenewedId:                cs.HasRenewedID,
		HasOwnSimCard:               cs.HasOwnSimCard,
		AgeAbove18:                  cs.AgeAbove18,
	}, nil
}

// Create implements creditscore.CreditScoreRepository.
func (c *CreditScoreRepository) Create(entity *dcreditscore.Entity) (*dcreditscore.Entity, *exception.Exception) {
	cs, err := c.Client.CreditScore.Create().
		SetCustomerID(entity.CustomerId).
		SetPaymentHistory(0).
		SetCreditUtilization(0).
		SetLengthOfCreditHistory(0).
		SetRecentCreditInquiries(0).
		SetTypesOfCreditAccounts(0).
		SetValue(300).
		Save(context.Background()) //this's initialization (so we use the default score value of 300 and all weights to 0)
	if err != nil {
		return nil, exception.InternalServerError("couldn't create a credit score", err)
	}
	return &dcreditscore.Entity{
		Id:         cs.ID,
		CustomerId: cs.Edges.Customer.ID,
		Value:      cs.Value,
	}, nil
}

func (csr *CreditScoreRepository) toEntity(cs *ent.CreditScore) *dcreditscore.Entity {
	if cs == nil {
		return nil
	}
	if cs.Edges.Customer != nil {
		return &dcreditscore.Entity{
			Id: cs.ID,
			// CustomerId: cs.Edges.Customer.ID,
			Value:                       cs.Value,
			PaymentHistoryWeight:        cs.PaymentHistory,
			CreditUtilizationWeight:     cs.CreditUtilization,
			LengthOfCreditHistoryWeight: cs.LengthOfCreditHistory,
			TypesOfCreditAccountsWeight: cs.TypesOfCreditAccounts,
			RecentCreditInquiriesWeight: cs.RecentCreditInquiries,
			CustomerId:                  cs.Edges.Customer.ID,
			HasAccount:                  cs.HasAccount,
			IsLoanCustomer:              cs.IsLoanCustomer,
			HasRenewedId:                cs.HasRenewedID,
			HasOwnSimCard:               cs.HasOwnSimCard,
			AgeAbove18:                  cs.AgeAbove18,
		}
	}
	return &dcreditscore.Entity{
		Id: cs.ID,
		// CustomerId: cs.Edges.Customer.ID,
		Value:                       cs.Value,
		PaymentHistoryWeight:        cs.PaymentHistory,
		CreditUtilizationWeight:     cs.CreditUtilization,
		LengthOfCreditHistoryWeight: cs.LengthOfCreditHistory,
		TypesOfCreditAccountsWeight: cs.TypesOfCreditAccounts,
		RecentCreditInquiriesWeight: cs.RecentCreditInquiries,
		HasAccount:                  cs.HasAccount,
		IsLoanCustomer:              cs.IsLoanCustomer,
		HasRenewedId:                cs.HasRenewedID,
		HasOwnSimCard:               cs.HasOwnSimCard,
		AgeAbove18:                  cs.AgeAbove18,
	}
}

// DeleteByCustomerId implements creditscore.CreditScoreRepository.
func (c *CreditScoreRepository) DeleteByCustomerId(customerId uuid.UUID) *exception.Exception {
	panic("unimplemented")
}

// GetByCustomerId implements creditscore.CreditScoreRepository.
func (csr *CreditScoreRepository) GetByCustomerId(customerId uuid.UUID) (*dcreditscore.GetCreditScoreResponse, *exception.Exception) {
	cust, err := csr.Client.Customer.Query().Where(customer.ID(customerId)).WithCreditScore().First(context.Background())
	if err != nil {
		if err.(*ent.NotFoundError) != nil {
			return nil, exception.NotFoundError("credit score not found")
		}
		return nil, exception.InternalServerError("couldn't get credit score", err)
	}
	// let's first call on update to recalculate credit scores
	cscore := csr.toEntity(cust.Edges.CreditScore)
	if cscore == nil {
		return nil, exception.NotFoundError("credit score not found")
	}
	cscore.CustomerId = cust.ID
	cs, uerr := csr.Update(cscore)
	cs.CustomerId = cust.ID
	if uerr != nil {
		return nil, uerr
	}
	log.Println("credit score updated", cs)
	// return &creditscore.GetCreditScoreResponse{
	// 	// CreditScore: &creditscore.Entity{
	// 	// 	Id:         cust.Edges.CreditScore.ID,
	// 	// 	CustomerId: cust.ID,
	// 	// 	Value:      cust.Edges.CreditScore.Value,
	// 	// },
	// 	CreditScore: cs,
	// 	Customer: &struct {
	// 		FullName string `json:"full_name"`
	// 	}{
	// 		FullName: cust.FirstName + " " + cust.LastName,
	// 	},
	// }, nil
	return nil, nil
}

// we should probably call on update to recalculate credit scores when get credit scores get's called...
// Update implements creditscore.CreditScoreRepository.
func (c *CreditScoreRepository) Update(entity *dcreditscore.Entity) (*dcreditscore.Entity, *exception.Exception) {
	log.Println("updating credit score", entity)
	// get all active accounts.
	log.Printf("customer id %v", entity.CustomerId)
	accounts, err := c.AccountRepo.GetAccountsByStatus(entity.CustomerId, "ACTIVE")
	if err != nil {
		return nil, err
	}
	for _, acc := range accounts {
		log.Println("account", acc.Name)
	}
	log.Println("active accounts", accounts)

	return entity, nil
}

func NewCreditScoreRepository(db *ent.Client, accRepo daccount.AccountRepository) dcreditscore.CreditScoreRepository {
	return &CreditScoreRepository{
		Client:      db,
		AccountRepo: accRepo,
	}
}
