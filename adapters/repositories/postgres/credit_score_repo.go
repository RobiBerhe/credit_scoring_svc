package postgres

import (
	"context"
	"credit_svc/adapters/database/ent"
	"credit_svc/adapters/database/ent/customer"
	creditscore "credit_svc/internal/credit_score"
	"credit_svc/pkg/exception"
	"log"

	"github.com/google/uuid"
)

type CreditScoreRepository struct {
	Client *ent.Client
}

// Create implements creditscore.CreditScoreRepository.
func (c *CreditScoreRepository) Create(entity *creditscore.Entity) (*creditscore.Entity, *exception.Exception) {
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
func (csr *CreditScoreRepository) GetByCustomerId(customerId uuid.UUID) (*creditscore.GetCreditScoreResponse, *exception.Exception) {
	// cs, err := c.Client.CreditScore.Query().WithCustomer().Where(predicate.CreditScore(customer.ID(customerId))).First(context.Background())
	// if err != nil {
	// 	if err.(*ent.NotFoundError) != nil {
	// 		return nil, exception.NotFoundError("credit score not found")
	// 	}
	// 	return nil, exception.InternalServerError("couldn't get credit score", err)
	// }
	// return &creditscore.Entity{
	// 	Id:         cs.ID,
	// 	CustomerId: cs.Edges.Customer.ID,
	// 	Value:      cs.Value,
	// }, nil
	cust, err := csr.Client.Customer.Query().Where(customer.ID(customerId)).WithCreditScore().First(context.Background())
	if err != nil {
		if err.(*ent.NotFoundError) != nil {
			return nil, exception.NotFoundError("credit score not found")
		}
		return nil, exception.InternalServerError("couldn't get credit score", err)
	}
	log.Printf("credit score of the customer :> %v is :> %v", cust, cust.Edges.CreditScore)
	return &creditscore.GetCreditScoreResponse{
		CreditScore: &creditscore.Entity{
			Id:         cust.Edges.CreditScore.ID,
			CustomerId: cust.ID,
			Value:      cust.Edges.CreditScore.Value,
		},
		Customer: &struct {
			FullName string `json:"full_name"`
		}{
			FullName: cust.FirstName + " " + cust.LastName,
		},
	}, nil
}

// Update implements creditscore.CreditScoreRepository.
func (c *CreditScoreRepository) Update(entity *creditscore.Entity) (*creditscore.Entity, *exception.Exception) {
	panic("unimplemented")
}

func NewCreditScoreRepository(db *ent.Client) creditscore.CreditScoreRepository {
	return &CreditScoreRepository{
		Client: db,
	}
}
