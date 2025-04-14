package creditscore

import "github.com/google/uuid"

type Entity struct {
	Id                          uuid.UUID `json:"id"`
	CustomerId                  uuid.UUID `json:"customer_id"`            //was 35% now 30% due to new factors
	PaymentHistoryWeight        float32   `json:"payment_history_weight"` // was 30% now 25% due to new factors
	CreditUtilizationWeight     float32   `json:"credit_utilization_weight"`
	LengthOfCreditHistoryWeight float32   `json:"length_of_credit_history_weight"`
	TypesOfCreditAccountsWeight int       `json:"types_credit_accounts_weight"`
	RecentCreditInquiriesWeight int       `json:"recent_credit_inquiries_weight"`
	//decsi's additional factors
	HasAccount     bool `json:"has_account"`
	IsLoanCustomer bool `json:"is_loan_customer"`
	HasRenewedId   bool `json:"has_renewed_id"`
	HasOwnSimCard  bool `json:"has_own_sim_card"`
	AgeAbove18     bool `json:"age_above_18"`
	Value          int  `json:"value"` //the credit score value
}
