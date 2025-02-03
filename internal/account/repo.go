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
	MakePaymentHistory(req *paymenthistory.MakePaymentHistoryRequest) (*Entity, *exception.Exception)
	GetPaymentHistories(accountId uuid.UUID) (*Entity, *exception.Exception)
	GetAccountsByStatus(customerId uuid.UUID, status string) ([]*Entity, *exception.Exception)
	GetAllAccounts(customerId uuid.UUID) ([]Entity, *exception.Exception)
	GetDistinctAccounts(customerId uuid.UUID) ([]string, *exception.Exception)
}
