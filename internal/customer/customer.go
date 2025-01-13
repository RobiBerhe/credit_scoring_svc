package customer

import (
	"credit_svc/internal/account"
	creditscore "credit_svc/internal/credit_score"
	"encoding/json"
	"log"
	"time"

	"github.com/google/uuid"
)

type Date struct {
	time.Time
}

func (t Date) String() string {
	return t.GoString()
}

func (t *Date) UnmarshalJSON(b []byte) error {
	layout := "2006-01-02"
	var dstr string
	if err := json.Unmarshal(b, &dstr); err != nil {
		return err
	}
	log.Println("the date string :>> ", dstr)
	d, err := time.Parse(layout, dstr)
	if err != nil {
		return err
	}
	t.Time = d
	return nil
}

type Entity struct {
	ID          uuid.UUID          `json:"id"`
	FirstName   string             `json:"first_name" validate:"required,min=3"`
	MiddleName  string             `json:"middle_name" validate:"required,min=3"`
	LastName    string             `json:"last_name" validate:"required,min=3"`
	PhoneNumer  string             `json:"phone_number" validate:"required"`
	BirthDate   Date               `json:"birth_date" validate:"required"`
	Accounts    []account.Entity   `json:"accounts,omitempty"`
	CreditScore creditscore.Entity `json:"credit_score,omitempty"` // we need to decide whether we want to store the credit score in the account or in the customer
}
