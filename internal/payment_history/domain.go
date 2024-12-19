package paymenthistory

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type PaymentStatus string

const (
	ON_TIME = "ON_TIME"
	LATE    = "LATE"
	MISSED  = "MISSED"
)

func (ps PaymentStatus) String() string {
	switch ps {
	case ON_TIME:
		return string(ON_TIME)
	case LATE:
		return string(LATE)
	case MISSED:
		return string(MISSED)
	default:
		return ""
	}
}

func (ps *PaymentStatus) UnmarshalJSON(b []byte) error {
	var pstr string
	if err := json.Unmarshal(b, &pstr); err != nil {
		return err
	}
	switch pstr {
	case string(ON_TIME), string(MISSED), string(LATE):
		*ps = PaymentStatus(pstr)
	default:
		return fmt.Errorf("invalid gender value %v, should be one of %v, %v or %v", pstr, ON_TIME, MISSED, LATE)
	}
	return nil
}

type Domain struct {
	PaymentHistoryId uuid.UUID     `json:"payment_history_id"`
	DueDate          time.Time     `json:"due_date"`
	PaymentDate      time.Time     `json:"payment_date"`
	Status           PaymentStatus `json:"status"`
	AccountId        uuid.UUID     `json:"account_id"`
}
