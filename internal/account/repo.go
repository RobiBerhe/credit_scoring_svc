package account

import (
	paymenthistory "credit_svc/internal/payment_history"
	"credit_svc/pkg/exception"

	"github.com/google/uuid"
)

type AccountRepository interface {
	CreateAccount(account *Entity) (*Entity, *exception.Exception)
	GetAccount(accountId uuid.UUID) (*Entity, *exception.Exception)
	UpdateAccount(account *Entity) (*Entity, *exception.Exception)
	MakePaymentHisotry(req *paymenthistory.MakePaymentHistoryRequest) (*Entity, *exception.Exception)
	GetPaymentHistories(accountId uuid.UUID) (*Entity, *exception.Exception)
}
