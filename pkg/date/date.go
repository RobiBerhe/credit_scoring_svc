package date

import (
	"encoding/json"
	"log"
	"time"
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
