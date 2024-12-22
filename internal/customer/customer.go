package customer

import (
	"credit_svc/internal/account"

	"github.com/google/uuid"
)

type Entity struct {
	UserId     uuid.UUID        `json:"user_id"`
	FirstName  string           `json:"first_name" validate:"required,min=3"`
	MiddleName string           `json:"middle_name" validate:"required,min=3"`
	LastName   string           `json:"last_name" validate:"required,min=3"`
	Account    []account.Entity `json:"accounts"`
}
