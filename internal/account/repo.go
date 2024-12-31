package account

import "credit_svc/pkg/exception"

type AccountRepository interface {
	CreateAccount(account *Entity) (*Entity, *exception.Exception)
	GetAccount(accountId string) (*Entity, *exception.Exception)
	UpdateAccount(account *Entity) (*Entity, *exception.Exception)
}
