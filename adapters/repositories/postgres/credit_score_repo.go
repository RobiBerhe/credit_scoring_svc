package postgres

import (
	"context"
	"credit_svc/adapters/database/ent"
	creditscore "credit_svc/internal/credit_score"
	"credit_svc/pkg/exception"

	"github.com/google/uuid"
)

type CreditScoreRepository struct {
	db *ent.Client
}

// Create implements creditscore.CreditScoreRepository.
func (c *CreditScoreRepository) Create(entity *creditscore.Entity) (*creditscore.Entity, *exception.Exception) {
	cs, err := c.db.CreditScore.Create().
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
	return &creditscore.Entity{
		Id:         cs.ID,
		CustomerId: cs.Edges.Customer.ID,
		Value:      cs.Value,
	}, nil
}

// DeleteByCustomerId implements creditscore.CreditScoreRepository.
func (c *CreditScoreRepository) DeleteByCustomerId(customerId uuid.UUID) *exception.Exception {
	panic("unimplemented")
}

// GetByCustomerId implements creditscore.CreditScoreRepository.
func (c *CreditScoreRepository) GetByCustomerId(customerId uuid.UUID) (*creditscore.Entity, *exception.Exception) {
	panic("unimplemented")
}

// Update implements creditscore.CreditScoreRepository.
func (c *CreditScoreRepository) Update(entity *creditscore.Entity) (*creditscore.Entity, *exception.Exception) {
	panic("unimplemented")
}

func NewCreditScoreRepository(db *ent.Client) creditscore.CreditScoreRepository {
	return &CreditScoreRepository{
		db: db,
	}
}
