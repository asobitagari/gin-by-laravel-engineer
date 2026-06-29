package main

import (
	"log"

	"github.com/asobitagari/gin-by-laravel-engineer/internal/db"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	database, err := db.Open()
	if err != nil {
		log.Fatal(err)
	}
	if err := db.Migrate(database); err != nil {
		log.Fatal(err)
	}
	if err := db.Seed(database); err != nil {
		log.Fatal(err)
	}
}
