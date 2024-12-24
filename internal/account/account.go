package account

import (
	creditscore "credit_svc/internal/credit_score"
	paymenthistory "credit_svc/internal/payment_history"

	"github.com/google/uuid"
)

type Entity struct {
	AccountId        uuid.UUID               `json:"account_id"`
	CustomerId       uuid.UUID               `json:"customer_id" validate:"required"`
	Name             string                  `json:"name" validate:"required"` //credit account product name
	PaymentHistories []paymenthistory.Entity `json:"payment_histories"`
	CreditScore      creditscore.Entity      `json:"credit_score"` // we need to decide whether we want to store the credit score in the account or in the customer
}
