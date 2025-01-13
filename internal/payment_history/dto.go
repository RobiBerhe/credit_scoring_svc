package paymenthistory

import (
	"credit_svc/pkg/date"
	"credit_svc/pkg/exception"
	"credit_svc/pkg/validator"

	"github.com/google/uuid"
)

type MakePaymentHistoryRequest struct {
	AccountID   uuid.UUID     `json:"account_id" validate:"required"`
	DueDate     date.Date     `json:"due_date" validate:"required"`
	Status      PaymentStatus `json:"status"` //will assgin default value based on due date and payment date comparison
	PaymentDate date.Date     `json:"payment_date" validate:"required"`
}

func (req *MakePaymentHistoryRequest) Validate() *exception.Exception {
	if errMgs := validator.Validate(req); len(errMgs) > 0 {
		return exception.ValidationError(errMgs)
	}
	return nil
}

// type MakePaymentHistoryResponse struct {
// 	Account *daccount.Entity `json:"account"`
// }

// type GetPaymentHistoriesResponse struct {
// 	AccountId        string   `json:"account_id"`
// 	PaymentHistories []Entity `json:"payment_histories"`
// }
