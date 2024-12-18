package paymenthistory

import (
	"github.com/google/uuid"
)

type Domain struct {
	PaymentHistoryId uuid.UUID `json:"payment_history_id"`
	AccountId        uuid.UUID `json:"account_id"`
}
