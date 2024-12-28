package main

import (
	"credit_svc/adapters/database"
	"credit_svc/adapters/http/router"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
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
	server.Run(fmt.Sprint(":", os.Getenv("PORT")))

}
