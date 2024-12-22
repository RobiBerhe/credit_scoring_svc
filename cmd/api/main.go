package main

import (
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

	server := router.NewRouter()
	server.Run(fmt.Sprint(":", os.Getenv("PORT")))

}
