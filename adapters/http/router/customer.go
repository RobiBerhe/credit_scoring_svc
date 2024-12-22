package router

import (
	"credit_svc/adapters/http/handler"
	"credit_svc/internal/customer"

	"github.com/gin-gonic/gin"
)

func Customer(rg *gin.RouterGroup) *gin.RouterGroup {
	svc := customer.NewService()
	ch := handler.NewCustomerHandler(&svc)

	cg := rg.Group("/customers")
	{
		cg.GET("/:userId", ch.GetCustomer)
		cg.POST("/", ch.CreateCustomer)
		cg.PUT("/:userId", ch.UpdateCustomer)
		cg.GET("/:userId/accounts", ch.GetCustomerAccounts)
		cg.GET("/:userId/accounts/:accountId", ch.GetCustomerAccount)
		cg.POST("/:userId/accounts", ch.CreateCustomerAccount)
		cg.PUT("/:userId/accounts/:accountId", ch.UpdateCustomerAccount)
	}

	return cg
}
