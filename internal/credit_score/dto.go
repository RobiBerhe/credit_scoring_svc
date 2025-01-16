package creditscore

import (
	"credit_svc/pkg/exception"
	"credit_svc/pkg/validator"
)

type CreateCreditScoreRequest struct {
	CreditScore *Entity `json:"credit_score" validate:"required"`
}

func (r *CreateCreditScoreRequest) Validate() *exception.Exception {
	if errMsgs := validator.Validate(r.CreditScore); len(errMsgs) > 0 {
		return exception.ValidationError(errMsgs)
	}
	return nil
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
