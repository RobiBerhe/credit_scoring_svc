package creditscore

import "github.com/google/uuid"

type Entity struct {
	Id                          uuid.UUID `json:"id"`
	CustomerId                  uuid.UUID `json:"customer_id" validate:"required"`
	PaymentHistoryWeight        float32   `json:"payment_history_weight" validate:"required"`
	CreditUtilizationWeight     float32   `json:"credit_utilization_weight" validate:"required"`
	LengthOfCreditHistoryWeight float32   `json:"length_of_credit_history_weight" validate:"required"`
	TypesOfCreditAccountsWeight int       `json:"types_credit_accounts_weight" validate:"required"`
	RecentCreditInquiriesWeight int       `json:"recent_credit_inquiries_weight" validate:"required"`
	Value                       int       `json:"value" validate:"required"`
}
