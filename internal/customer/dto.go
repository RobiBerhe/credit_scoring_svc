package customer

import (
	"credit_svc/internal/account"
	"credit_svc/pkg/exception"
	"credit_svc/pkg/validator"
)

// type CreateCustomerRequest struct {
// 	Customer Entity `json:"customer"`
// }

type CreateCustomerRequest struct {
	FirstName      string `json:"first_name" validate:"required,min=3"`
	MiddleName     string `json:"middle_name" validate:"required,min=3"`
	LastName       string `json:"last_name" validate:"required,min=3"`
	PhoneNumer     string `json:"phone_number" validate:"required"`
	BirthDate      Date   `json:"birth_date" validate:"required"`
	HasAccount     bool   `json:"has_account"`
	IsLoanCustomer bool   `json:"is_loan_customer"` // lets use false as default when a user is being created as they are not a loan customer yet when a user first registers as a loan account or something (maybe an active loan account). we set this as true
	HasRenewedId   bool   `json:"has_renewed_id"`
	HasOwnSimCard  bool   `json:"has_own_sim_card"`
	AgeAbove18     bool   `json:"age_above_18"`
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

// func (req *CreateCustomerRequest) Validate() *exception.Exception {
// 	if errMgs := validator.Validate(req.Customer); len(errMgs) > 0 {
// 		// return exception.WithMessage(strings.Join(errMgs, ", ")).WithStatus(400)
// 		// return exception.WithMessage(strings.Join(errMgs, ", ")).WithType(exception.ErrInvalidRequest)
// 		return exception.ValidationError(errMgs)
// 	}
// 	return nil
// }

func (req *CreateCustomerRequest) Validate() *exception.Exception {
	if errMgs := validator.Validate(req); len(errMgs) > 0 {
		// return exception.WithMessage(strings.Join(errMgs, ", ")).WithStatus(400)
		// return exception.WithMessage(strings.Join(errMgs, ", ")).WithType(exception.ErrInvalidRequest)
		return exception.ValidationError(errMgs)
	}
	return nil
}

func (req *CreateCustomerRequest) ToEntity() *Entity {
	return &Entity{
		FirstName:  req.FirstName,
		MiddleName: req.MiddleName,
		LastName:   req.LastName,
		PhoneNumer: req.PhoneNumer,
		BirthDate:  req.BirthDate,
	}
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
