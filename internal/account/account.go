package account

import "github.com/google/uuid"

type Domain struct {
	AccountId uuid.UUID `json:"account_id"`
}
