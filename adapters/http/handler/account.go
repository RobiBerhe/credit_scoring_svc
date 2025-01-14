package handler

import (
	"credit_svc/internal/account"
	paymenthistory "credit_svc/internal/payment_history"
	"credit_svc/pkg/exception"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type AccountHandler struct {
	AccountService account.Service
}

func (handler *AccountHandler) Makepayment(c *gin.Context) {
	var req paymenthistory.MakePaymentHistoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	accId, err := uuid.Parse(c.Param("accountId"))
	if err != nil {
		c.Error(exception.InvalidRequest("invalid account id"))
		return
	}
	req.AccountID = accId
	res, rerr := handler.AccountService.MakePaymentHistory(&req)
	if rerr != nil {
		c.Error(rerr)
		return
	}
	c.JSON(200, res)
}

func (handler *AccountHandler) GetPaymentHistories(c *gin.Context) {
	accId, err := uuid.Parse(c.Param("accountId"))
	if err != nil {
		c.Error(exception.InvalidRequest("invalid account id"))
		return
	}
	res, rerr := handler.AccountService.GetPaymentHistories(accId)
	if rerr != nil {
		c.Error(rerr)
		return
	}
	c.JSON(200, res)
}

func (h *AccountHandler) UpdateCustomerAccount(c *gin.Context) {
	accountId, err := uuid.Parse(c.Param("accountId"))
	if err != nil {
		c.Error(exception.InvalidRequest("invalid account id"))
		return
	}
	var req account.UpdateAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	req.Account.AccountId = accountId
	res, rerr := h.AccountService.UpdateAccount(&req)
	if rerr != nil {
		c.Error(rerr)
		return
	}
	c.JSON(200, res)
}

func NewAccountHandler(accountService account.Service) *AccountHandler {
	return &AccountHandler{AccountService: accountService}
}
