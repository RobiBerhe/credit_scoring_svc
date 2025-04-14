package router

import (
	"credit_svc/adapters/database/ent"
	"credit_svc/adapters/http/handler"
	"credit_svc/adapters/repositories/postgres"
	"credit_svc/adapters/repositories/postgres/iqrepo"
	creditscore "credit_svc/internal/credit_score"

	"github.com/gin-gonic/gin"
)

func CreditScore(rg *gin.RouterGroup, client *ent.Client) *gin.RouterGroup {
	crepo := postgres.NewCustomerRepository(client)
	acrepo := postgres.NewAccountRepository(client, crepo)
	inqRepo := iqrepo.NewInquiryRepo(client)
	csrepo := postgres.NewCreditScoreRepository(client, acrepo)
	cssvc := creditscore.NewService(csrepo, acrepo, inqRepo)
	cshandler := handler.NewCreditScoreHandler(cssvc)

	csrg := rg.Group("/credit-scores")
	{
		csrg.GET("/:customerId", cshandler.GetCustomerCreditScore)
		csrg.POST("/calculate-credit-limit/:customerId", cshandler.CalculateCreditLimit)
	}

	return csrg
}
