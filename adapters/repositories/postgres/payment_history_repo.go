package postgres

import (
	"credit_svc/adapters/database/ent"
	dpaymenthistory "credit_svc/internal/payment_history"
	"credit_svc/pkg/exception"
)

type PaymentHistoryRepository struct {
	Client *ent.Client
}

// MakePaymentHistory implements paymenthistory.PaymentHistoryRepository.
func (p *PaymentHistoryRepository) MakePaymentHistory(paymentHistory *dpaymenthistory.Entity) (*dpaymenthistory.Entity, *exception.Exception) {
	panic("unimplemented")
}

// ToDomainEntity implements paymenthistory.PaymentHistoryRepository.
func (p *PaymentHistoryRepository) ToDomainEntity(paymentHistory *interface{}) *dpaymenthistory.Entity {
	panic("unimplemented")
}

func NewPaymentHistoryRepository(client *ent.Client) dpaymenthistory.PaymentHistoryRepository {
	return &PaymentHistoryRepository{
		Client: client,
	}
}
