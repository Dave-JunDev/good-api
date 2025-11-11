package main

import (
	"context"
	"log"
	"time"
	"user-api/internal/api"
	"user-api/internal/core"
	"user-api/internal/db"
	"user-api/internal/repository"

	"github.com/joho/godotenv"
)

func main() {

	if err := godotenv.Load(); err != nil {
		log.Println("Warning: No .env file found, relying on environment variables.")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	dbClient, err := db.NewClient()
	if err != nil {
		log.Fatalf("Failed to create DB client: %v", err)
	}
	defer dbClient.Close()

	if err := dbClient.RunMigrations(ctx); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}
	log.Println("Database migrations applied successfully.")

	userRepo := repository.NewUserRepository(dbClient.Client)

	userService := core.NewUserService(userRepo)

	userHandler := api.NewUserHandler(userService)

	router := api.NewRouter(userHandler)
	router.Run(":5050")
}
