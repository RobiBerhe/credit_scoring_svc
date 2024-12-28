package customer

import (
	"credit_svc/pkg/exception"
	"credit_svc/pkg/validator"
	"strings"
)

type CreateCustomerRequest struct {
	Customer Entity `json:"customer"`
}

type CreateCustomerResponse struct {
	Customer *Entity `json:"customer"`
}

func (req *CreateCustomerRequest) Validate() *exception.Exception {
	if errMgs := validator.Validate(req.Customer); len(errMgs) > 0 {
		return exception.WithMessage(strings.Join(errMgs, ", ")).WithStatus(400)
	}
	return nil
}
