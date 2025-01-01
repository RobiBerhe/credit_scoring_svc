package account

import (
	"credit_svc/pkg/exception"

	"github.com/google/uuid"
)

type AccountRepository interface {
	CreateAccount(account *Entity) (*Entity, *exception.Exception)
	GetAccount(accountId uuid.UUID) (*Entity, *exception.Exception)
	UpdateAccount(account *Entity) (*Entity, *exception.Exception)
	MakePaymentHisotry(req *MakePaymentHistoryRequest) (*Entity, *exception.Exception)
	GetPaymentHistories(accountId uuid.UUID) (*Entity, *exception.Exception)
}
