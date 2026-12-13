package main

import (
	"context"
	"log"

	"github.com/akanhotheDev/PaySplit/internal/database"
)

func main() {
	db, err := database.Open(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := database.ApplyMigrations(context.Background(), db); err != nil {
		log.Fatal(err)
	}

	log.Println("Database migrations completed successfully")
}
