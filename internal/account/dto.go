package account

import (
	paymenthistory "credit_svc/internal/payment_history"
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

// type MakePaymentHistoryRequest struct {
// 	AccountID   uuid.UUID                    `json:"account_id" validate:"required"`
// 	DueDate     date.Date                    `json:"due_date" validate:"required"`
// 	Status      paymenthistory.PaymentStatus `json:"status"` //will assgin default value based on due date and payment date comparison
// 	PaymentDate date.Date                    `json:"payment_date" validate:"required"`
// }

// func (req *MakePaymentHistoryRequest) Validate() *exception.Exception {
// 	if errMgs := validator.Validate(req); len(errMgs) > 0 {
// 		return exception.ValidationError(errMgs)
// 	}
// 	return nil
// }

// type MakePaymentResponse struct {
// 	Account *Entity `json:"account"`
// }

// type GetPaymentHistoriesResponse struct {
// 	AccountId        string                  `json:"account_id"`
// 	PaymentHistories []paymenthistory.Entity `json:"payment_histories"`
// }

type MakePaymentHistoryResponse struct {
	Account *Entity `json:"account"`
}

type GetPaymentHistoriesResponse struct {
	AccountId        string                  `json:"account_id"`
	PaymentHistories []paymenthistory.Entity `json:"payment_histories"`
}

type UpdateAccountResponse struct {
	Account *Entity `json:"account"`
}

type UpdateAccountRequest struct {
	Account Entity `json:"account"`
}

func (req *UpdateAccountRequest) Validate() *exception.Exception {
	if errMgs := validator.Validate(req.Account); len(errMgs) > 0 {
		return exception.ValidationError(errMgs)
	}
	return nil
}
