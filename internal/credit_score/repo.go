package creditscore

import (
	"credit_svc/pkg/exception"

	"github.com/google/uuid"
)

type CreditScoreRepository interface {
	Create(entity *Entity) (*Entity, *exception.Exception)
	GetByCustomerId(customerId uuid.UUID) (*GetCreditScoreResponse, *exception.Exception)
	Update(entity *Entity) (*Entity, *exception.Exception)
	DeleteByCustomerId(customerId uuid.UUID) *exception.Exception
}
