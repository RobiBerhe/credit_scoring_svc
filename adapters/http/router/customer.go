package router

import (
	"credit_svc/adapters/database/ent"
	"credit_svc/adapters/http/handler"
	"credit_svc/adapters/repositories/postgres"
	"credit_svc/internal/account"
	"credit_svc/internal/customer"

	"github.com/gin-gonic/gin"
)

func Customer(rg *gin.RouterGroup, client *ent.Client) *gin.RouterGroup {
	crepo := postgres.NewCustomerRepository(client)
	svc := customer.NewService(crepo)
	accountSvc := account.NewService()
	ch := handler.NewCustomerHandler(&svc, &accountSvc)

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
