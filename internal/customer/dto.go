package customer

import (
	"credit_svc/internal/account"
	"credit_svc/pkg/exception"
	"credit_svc/pkg/validator"
)

type CreateCustomerRequest struct {
	Customer Entity `json:"customer"`
}

type CreateCustomerResponse struct {
	Customer *Entity `json:"customer"`
}

type GetCustomerResponse struct {
	Customer *Entity `json:"customer"`
}

type InquiryResponse struct {
	Msg string `json:"msg"`
}

func (req *CreateCustomerRequest) Validate() *exception.Exception {
	if errMgs := validator.Validate(req.Customer); len(errMgs) > 0 {
		// return exception.WithMessage(strings.Join(errMgs, ", ")).WithStatus(400)
		// return exception.WithMessage(strings.Join(errMgs, ", ")).WithType(exception.ErrInvalidRequest)
		return exception.ValidationError(errMgs)
	}
	return nil
}

type UpdateCustomerRequest struct {
	Customer Entity `json:"customer"`
}

func (req *UpdateCustomerRequest) Validate() *exception.Exception {
	if errMgs := validator.Validate(req.Customer); len(errMgs) > 0 {
		return exception.ValidationError(errMgs)
	}
	return nil
}

type UpdateCustomerResponse struct {
	Customer *Entity `json:"customer"`
}

type GetCustomerAccountResponse struct {
	Customer *Entity         `json:"customer"`
	Account  *account.Entity `json:"account"`
}
