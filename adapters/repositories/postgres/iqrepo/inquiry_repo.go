package iqrepo

import (
	"credit_svc/adapters/database/ent"
	"credit_svc/adapters/database/ent/inquiries"
	"credit_svc/pkg/exception"
	"log"

	"github.com/google/uuid"
	"golang.org/x/net/context"
)

type InQuiryRepo struct {
	Client *ent.Client
}

type InquiryEntity struct {
	Id         uuid.UUID `json:"id"`
	CustomerId uuid.UUID `json:"customer_id"`
}

func (i *InQuiryRepo) GetInquiriesCount(customerId uuid.UUID) (int, *exception.Exception) {
	// c, err := i.Client.Inquiries.Query().QueryInqCustomer().Where(customer.ID(customerId)).Count(context.Background())
	c, err := i.Client.Inquiries.Query().Where(inquiries.CustomerID(customerId)).Count(context.Background())
	if err != nil {
		return 0, exception.InternalServerError(err.Error(), err)
	}
	log.Printf("count :> %d", c)
	return c, nil
}

func NewInquiryRepo(client *ent.Client) InQuiryRepo {
	return InQuiryRepo{Client: client}
}
