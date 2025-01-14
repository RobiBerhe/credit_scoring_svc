package handler

import (
	"credit_svc/internal/account"
	"credit_svc/internal/customer"
	"credit_svc/pkg/exception"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type CustomerHandler struct {
	CustomerService customer.Service
	AccountService  account.Service
}

func (handler *CustomerHandler) GetCustomer(c *gin.Context) {
	userId, err := uuid.Parse(c.Param("userId"))
	if err != nil {
		ex := exception.WithMessage("invalid customer id").WithStatus(400).WithType(exception.ErrInvalidRequest)
		c.Error(ex)
		return
	}
	res, gerr := handler.CustomerService.GetCustomer(userId)
	if gerr != nil {
		c.Error(gerr)
		return
	}
	c.JSON(200, res)
}

func (handler *CustomerHandler) GetCustomerByPhoneNumber(c *gin.Context) {
	// get phone number from param
	phone := c.Param("phone")
	// call service to get customer by phone number
	res, err := handler.CustomerService.GetCustomerByPhoneNumber(phone)
	if err != nil {
		c.Error(err)
		return
	}
	c.JSON(200, res)
}

func (handler *CustomerHandler) CreateCustomer(c *gin.Context) {
	var req customer.CreateCustomerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	res, err := handler.CustomerService.CreateCustomer(req)
	if err != nil {
		c.Error(err)
		return
	}
	c.JSON(201, res)

}

func (handler *CustomerHandler) UpdateCustomer(c *gin.Context) {
	log.Println("[handler]update customer")
	var req customer.UpdateCustomerRequest
	id, err := uuid.Parse(c.Param("userId"))
	if err != nil {
		ex := exception.WithMessage("invalid customer id").WithStatus(400).WithType(exception.ErrInvalidRequest)
		c.Error(ex)
		return
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	req.Customer.ID = id
	res, serr := handler.CustomerService.UpdateCustomer(req)
	if serr != nil {
		log.Println("[handler] error updating customer", serr)
		c.Error(serr)
		return
	}
	c.JSON(200, res)
}

func (handler *CustomerHandler) GetCustomerAccounts(c *gin.Context) {
	id, err := uuid.Parse(c.Param("userId"))
	if err != nil {
		ex := exception.WithMessage("invalid customer id").WithStatus(400).WithType(exception.ErrInvalidRequest)
		c.Error(ex)
		return
	}
	res, serr := handler.CustomerService.GetCustomer(id)
	if serr != nil {
		c.Error(serr)
		return
	}
	c.JSON(200, res)
}

// func (handler *CustomerHandler) GetCustomerAccount(c *gin.Context) {
// 	userId, err := uuid.Parse(c.Param("userId"))
// 	if err != nil {
// 		ex := exception.WithMessage("invalid customer id").WithStatus(400).WithType(exception.ErrInvalidRequest)
// 		c.Error(ex)
// 		return
// 	}
// 	accId, err := uuid.Parse(c.Param("accountId"))
// 	if err != nil {
// 		ex := exception.WithMessage("invalid account id").WithStatus(400).WithType(exception.ErrInvalidRequest)
// 		c.Error(ex)
// 		return
// 	}

// 	c.JSON(200, gin.H{"msg": "get customer account"})
// }

func (handler *CustomerHandler) CreateCustomerAccount(c *gin.Context) {
	customerId, err := uuid.Parse(c.Param("userId"))
	if err != nil {
		ex := exception.WithMessage("invalid customer id").WithStatus(400).WithType(exception.ErrInvalidRequest)
		c.Error(ex)
		return
	}
	var req account.CreateAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	req.Account.CustomerId = customerId
	res, aerr := handler.AccountService.CreateCustomerAccount(&req)
	if aerr != nil {
		c.Error(aerr)
		return
	}

	c.JSON(201, res)
}

func (handler *CustomerHandler) UpdateCustomerAccount(c *gin.Context) {
	c.JSON(200, gin.H{"msg": "update customer account"})
}

func NewCustomerHandler(svc *customer.Service, accSvc *account.Service) *CustomerHandler {
	return &CustomerHandler{CustomerService: *svc, AccountService: *accSvc}
}
