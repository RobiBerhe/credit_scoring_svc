package router

import (
	"credit_svc/adapters/database/ent"

	"github.com/gin-gonic/gin"
)

func Account(rg *gin.RouterGroup, client *ent.Client) *gin.RouterGroup {

	ag := rg.Group("/accounts")
	{
		ag.POST("/:accountId", func(c *gin.Context) {
			// Create account
		})
	}

	return ag
}
