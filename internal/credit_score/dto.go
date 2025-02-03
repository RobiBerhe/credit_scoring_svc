package creditscore

import (
	"credit_svc/pkg/exception"
	"credit_svc/pkg/validator"

	"github.com/google/uuid"
)

type CreateCreditScoreRequest struct {
	// CreditScore *Entity `json:"credit_score" validate:"required"`
	CreditScore *struct {
		Id                          uuid.UUID `json:"id"`
		CustomerId                  uuid.UUID `json:"customer_id" validate:"required"`
		PaymentHistoryWeight        float32   `json:"payment_history_weight" validate:"required"`
		CreditUtilizationWeight     float32   `json:"credit_utilization_weight" validate:"required"`
		LengthOfCreditHistoryWeight float32   `json:"length_of_credit_history_weight" validate:"required"`
		TypesOfCreditAccountsWeight int       `json:"types_credit_accounts_weight" validate:"required"`
		RecentCreditInquiriesWeight int       `json:"recent_credit_inquiries_weight" validate:"required"`
		Value                       int       `json:"value" validate:"required"`
	} `json:"credit_score" validate:"required"`
}

func (r *CreateCreditScoreRequest) Validate() *exception.Exception {
	if errMsgs := validator.Validate(r.CreditScore); len(errMsgs) > 0 {
		return exception.ValidationError(errMsgs)
	}
	return nil
}

func (ccsrq *CreateCreditScoreRequest) ToEntity() *Entity {
	return &Entity{
		Id:                          ccsrq.CreditScore.Id,
		CustomerId:                  ccsrq.CreditScore.CustomerId,
		PaymentHistoryWeight:        ccsrq.CreditScore.PaymentHistoryWeight,
		CreditUtilizationWeight:     ccsrq.CreditScore.CreditUtilizationWeight,
		LengthOfCreditHistoryWeight: ccsrq.CreditScore.LengthOfCreditHistoryWeight,
		TypesOfCreditAccountsWeight: ccsrq.CreditScore.TypesOfCreditAccountsWeight,
		RecentCreditInquiriesWeight: ccsrq.CreditScore.RecentCreditInquiriesWeight,
		Value:                       ccsrq.CreditScore.Value,
	}
}

type UpdateCreditScoreRequest struct {
	CreditScore *Entity `json:"credit_score" validate:"required"`
}

func (r *UpdateCreditScoreRequest) Validate() *exception.Exception {
	if errMsgs := validator.Validate(r.CreditScore); len(errMsgs) > 0 {
		return exception.ValidationError(errMsgs)
	}
	return nil
}

// type GetCreditScoreResponse struct {
// 	Customer *struct {
// 		FullName string `json:"full_name"`
// 		// AccountNumber string `json:"account_number"`
// 	}
// 	CreditScore *Entity
// }

type GetCreditScoreResponse struct {
	CreditScore int `json:"credit_score"`
}
