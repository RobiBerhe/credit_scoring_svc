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

// GetCustomerCreditScore retrieves the credit score of a specific customer.
// @Summary Get Customer Credit Score
// @Description Retrieves the credit score for a given customer ID.
// @Tags Credit Score
// @Accept  json
// @Produce  json
// @Param customerId path string true "Customer ID"
// @Router /api/credit-scores/credit-score/{customerId} [get]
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

func (h *CreditScoreHandler) CalculateCreditLimit(c *gin.Context) {
	customerId := uuid.MustParse(c.Param("customerId"))
	var req creditscore.CalculateCreditLimitRequest
	req.CustomerId = customerId
	if err := c.ShouldBindJSON(&req); err != nil {
		ex := exception.WithMessage("invalid request").WithStatus(400).WithType(exception.ErrInvalidRequest)
		c.Error(ex)
		return
	}
	res, err := h.CreditScoreService.CalculateCreditLimit(&req)
	if err != nil {
		c.Error(err)
		return
	}
	c.JSON(200, res)
}

func NewCreditScoreHandler(creditScoreService creditscore.Service) *CreditScoreHandler {
	return &CreditScoreHandler{
		CreditScoreService: creditScoreService,
	}
}
