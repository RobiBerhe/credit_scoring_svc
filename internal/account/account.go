package account

import (
	paymenthistory "credit_svc/internal/payment_history"
	"credit_svc/pkg/date"

	"github.com/google/uuid"
)

type AccountStatus string

const (
	// PENDING = "PENDING"
	ACTIVE = "ACTIVE"
	CLOSED = "CLOSED"
)

func (as AccountStatus) String() string {
	switch as {
	case ACTIVE:
		return string(ACTIVE)
	case CLOSED:
		return string(CLOSED)
	// case PENDING:
	// 	return string(PENDING)
	default:
		return ""
	}
}

type Entity struct {
	AccountId        uuid.UUID               `json:"account_id"`
	CustomerId       uuid.UUID               `json:"customer_id,omitempty" validate:"required"`
	Name             string                  `json:"name" validate:"required"` //credit account product name
	PaymentHistories []paymenthistory.Entity `json:"payment_histories,omitempty"`
	// Status           AccountStatus           `json:"status" validate:"required"`
	Status           AccountStatus `json:"status"`
	CurrentBalance   float32       `json:"current_balance" validate:"required"`
	TotalCreditLimit float32       `json:"total_credit_limit" validate:"required"`
	CreatedAt        date.Date     `json:"created_at"`
	// CreditScore      creditscore.Entity      `json:"credit_score"` // we need to decide whether we want to store the credit score in the account or in the customer
}
