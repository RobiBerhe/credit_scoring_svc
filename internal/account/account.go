package account

import (
	creditscore "credit_svc/internal/credit_score"
	paymenthistory "credit_svc/internal/payment_history"

	"github.com/google/uuid"
)

type Domain struct {
	AccountId        uuid.UUID               `json:"account_id"`
	CustomerId       uuid.UUID               `json:"customer_id"`
	PaymentHistories []paymenthistory.Domain `json:"payment_histories"`
	CreditScore      creditscore.Domain      `json:"credit_score"`
}
