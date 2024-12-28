package database

import (
	"context"
	"credit_svc/adapters/database/ent"
	"log"

	_ "github.com/lib/pq"
)

type pgConnection struct {
	Client *ent.Client
}

func NewPgConnection(dbURL string) (*pgConnection, error) {
	log.Println("connecting...", dbURL)
	client, err := ent.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf("couldn't establish postgress database connection to: %v: %v", dbURL, err)
	}
	// run auto migration
	if err := client.Schema.Create(context.Background()); err != nil {
		log.Fatal("failed migrating schema resources :", err)
	}
	return &pgConnection{Client: client}, nil
}

func (pgc *pgConnection) Close() {
	if err := pgc.Client.Close(); err != nil {
		log.Fatal("couldn't close pg connection:", err)
	}
}
