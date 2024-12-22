package handler

import (
	"credit_svc/internal/customer"

	"github.com/gin-gonic/gin"
)

type CustomerHandler struct {
	CustomerService customer.Service
}

func (handler *CustomerHandler) GetCustomer(c *gin.Context) {
	c.JSON(200, gin.H{"msg": "customer handler"})
}

func (handler *CustomerHandler) CreateCustomer(c *gin.Context) {
	var req customer.CreateCustomerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	res, err := handler.CustomerService.CreateCustomer(req)
	if err != nil {
		c.JSON(err.Status, gin.H{"error": err.Message})
		return
	}
	c.JSON(201, res)

}

func (handler *CustomerHandler) UpdateCustomer(c *gin.Context) {
	c.JSON(200, gin.H{"msg": "update customer"})
}

func (handler *CustomerHandler) GetCustomerAccounts(c *gin.Context) {
	c.JSON(200, gin.H{"msg": "get customer accounts"})
}

func (handler *CustomerHandler) GetCustomerAccount(c *gin.Context) {
	c.JSON(200, gin.H{"msg": "get customer account"})
}

func (handler *CustomerHandler) CreateCustomerAccount(c *gin.Context) {
	c.JSON(200, gin.H{"msg": "create customer account"})
}

func (handler *CustomerHandler) UpdateCustomerAccount(c *gin.Context) {
	c.JSON(200, gin.H{"msg": "update customer account"})
}

func NewCustomerHandler(svc *customer.Service) *CustomerHandler {
	return &CustomerHandler{CustomerService: *svc}
}
