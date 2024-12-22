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
	}

	return cg
}
