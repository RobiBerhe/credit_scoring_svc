package paymenthistory

import "credit_svc/pkg/exception"

type PaymentHistoryRepository interface {
	ToDomainEntity(paymentHistory *interface{}) *Entity
	MakePaymentHistory(paymentHistory *Entity) (*Entity, *exception.Exception)
}
