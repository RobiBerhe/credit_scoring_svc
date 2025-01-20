package router

import (
	"credit_svc/adapters/database/ent"
	"credit_svc/adapters/http/handler"
	"credit_svc/adapters/repositories/postgres"
	creditscore "credit_svc/internal/credit_score"

	"github.com/gin-gonic/gin"
)

func CreditScore(rg *gin.RouterGroup, client *ent.Client) *gin.RouterGroup {

	csrepo := postgres.NewCreditScoreRepository(client)
	cssvc := creditscore.NewService(csrepo)
	cshandler := handler.NewCreditScoreHandler(cssvc)

	csrg := rg.Group("/credit-scores")
	{
		csrg.GET("/:customerId", cshandler.GetCustomerCreditScore)
	}

	return csrg
}
