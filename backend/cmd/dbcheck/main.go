package main

import (
	"context"
	"fmt"
	"log"

	"github.com/akanhotheDev/PaySplit/internal/database"
)

func main() {
	db, err := database.Open(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	var currentDB, currentUser string
	err = db.QueryRowContext(
		context.Background(),
		"SELECT current_database(), current_user",
	).Scan(&currentDB, &currentUser)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Database connection successful: database=%s user=%s\n", currentDB, currentUser)
}
