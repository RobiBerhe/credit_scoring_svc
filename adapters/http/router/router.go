package router

import (
	"credit_svc/adapters/database/ent"
	"credit_svc/adapters/http/middleware"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func NewRouter(client *ent.Client) *gin.Engine {

	server := gin.Default()
	server.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
		AllowHeaders:     []string{"*"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))
	// server.Use(middleware.MiddlewareTest())
	server.Use(middleware.ErrorHandler())
	rg := server.Group("/api")
	{
		Customer(rg, client)
		Account(rg, client)
		CreditScore(rg, client)
	}

	return server

}
