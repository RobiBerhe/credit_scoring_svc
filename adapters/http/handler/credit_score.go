package handler

import (
	creditscore "credit_svc/internal/credit_score"
	"credit_svc/pkg/exception"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type CreditScoreHandler struct {
	CreditScoreService creditscore.Service
}

func (h *CreditScoreHandler) GetCustomerCreditScore(c *gin.Context) {
	customerIdParam := c.Param("customerId")
	customerId, err := uuid.Parse(customerIdParam)
	if err != nil {
		ex := exception.WithMessage("invalid customer id").WithStatus(400).WithType(exception.ErrInvalidRequest)
		c.Error(ex)
		return
	}
	res, serr := h.CreditScoreService.GetCreditScore(customerId)
	if serr != nil {
		c.Error(serr)
		return
	}
	c.JSON(200, res)

	// Add your logic to get the credit score using customerId

}

func NewCreditScoreHandler(creditScoreService creditscore.Service) *CreditScoreHandler {
	return &CreditScoreHandler{
		CreditScoreService: creditScoreService,
	}
}
