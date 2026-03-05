package main

import (
	"basis-be/database"
	"basis-be/models"
	"basis-be/repository"
	"basis-be/services"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load("../.env")
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	dbPath := os.Getenv("DB_PATH")
	jwtSecret := os.Getenv("JWT_SECRET")

	db := database.InitDB(dbPath)
	userRepo := repository.NewGORMUserRepository(db)
	authService := services.NewAuthService(userRepo, jwtSecret)

	user := &models.User{
		FirstName: "Al",
		LastName:  "Morris",
		Email:     "paarsar@gmail.com",
		Type:      models.UserTypeBasisOps,
	}

	password := "almorris78!"

	err = authService.Register(user, password)
	if err != nil {
		log.Fatalf("Failed to create user: %v", err)
	}

	fmt.Printf("Successfully created Basis Ops user: %s %s (%s)\n", user.FirstName, user.LastName, user.Email)
}
