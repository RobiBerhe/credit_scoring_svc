package main

import (
	"credit_svc/adapters/database"
	"credit_svc/adapters/http/router"
	_ "credit_svc/docs"
	"fmt"
	"log"
	"os"

	_ "credit_svc/docs"

	"github.com/joho/godotenv"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func main() {

	if err := godotenv.Load(); err != nil {
		log.Fatalf("couldn't load .env files: %v", err)
	}

	pgconn, err := database.NewPgConnection(os.Getenv("PGRES_DB_URI"))

	if err != nil {
		log.Fatalf("couldn't establish postgress database connection: %v", err)
	}
	defer pgconn.Close()

	server := router.NewRouter(pgconn.Client)
	server.GET("/docs/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	server.Run(fmt.Sprint(":", os.Getenv("PORT")))

}
