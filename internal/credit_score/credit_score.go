package creditscore

import "github.com/google/uuid"

type Entity struct {
	Id                          uuid.UUID `json:"id"`
	CustomerId                  uuid.UUID `json:"customer_id"`
	PaymentHistoryWeight        float32   `json:"payment_history_weight"`
	CreditUtilizationWeight     float32   `json:"credit_utilization_weight"`
	LengthOfCreditHistoryWeight float32   `json:"length_of_credit_history_weight"`
	TypesOfCreditAccountsWeight int       `json:"types_credit_accounts_weight"`
	RecentCreditInquiriesWeight int       `json:"recent_credit_inquiries_weight"`
	Value                       int       `json:"value"`
}
