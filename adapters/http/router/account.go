package router

import (
	"credit_svc/adapters/database/ent"
	"credit_svc/adapters/http/handler"
	"credit_svc/adapters/repositories/postgres"
	"credit_svc/internal/account"

	"github.com/gin-gonic/gin"
)

func Account(rg *gin.RouterGroup, client *ent.Client) *gin.RouterGroup {

	crepo := postgres.NewCustomerRepository(client)
	acrepo := postgres.NewAccountRepository(client, crepo)
	acsvc := account.NewService(acrepo)
	ah := handler.NewAccountHandler(acsvc)

	ag := rg.Group("/accounts")
	{
		ag.POST("/:accountId/make-payment", ah.Makepayment)
		ag.GET("/:accountId/payment-histories", ah.GetPaymentHistories)
		ag.PUT("/:accountId", ah.UpdateCustomerAccount)
	}

	return ag
}
