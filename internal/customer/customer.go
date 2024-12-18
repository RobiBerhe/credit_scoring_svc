package customer

import (
	"credit_svc/internal/account"

	"github.com/google/uuid"
)

type Domain struct {
	UserId     uuid.UUID        `json:"user_id"`
	FirstName  string           `json:"first_name"`
	MiddleName string           `json:"middle_name"`
	LastName   string           `json:"last_name"`
	Account    []account.Domain `json:"accounts"`
}
