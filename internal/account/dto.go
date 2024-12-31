package account

import (
	"credit_svc/pkg/exception"
	"credit_svc/pkg/validator"
)

type CreateAccountRequest struct {
	Account Entity `json:"account"`
}

type CreateAccountResponse struct {
	Account *Entity `json:"account"`
}

func (req *CreateAccountRequest) Validate() *exception.Exception {
	if errMgs := validator.Validate(req.Account); len(errMgs) > 0 {
		return exception.ValidationError(errMgs)
	}
	return nil
}
