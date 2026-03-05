package database

import (
	"basis-be/models"
	"log"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

// InitDB initializes the database and performs auto-migrations
func InitDB(dbPath string) *gorm.DB {
	var err error
	DB, err = gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}

	log.Println("Starting database migrations...")
	err = DB.AutoMigrate(
		&models.User{},
		&models.Merchant{},
		&models.APIKey{},
		&models.Webhook{},
		&models.Campaign{},
		&models.Policy{},
		&models.Customer{},
		&models.LinkedAccount{},
		&models.Transaction{},
		&models.Award{},
	)
	if err != nil {
		log.Fatalf("failed to migrate database: %v", err)
	}

	return DB
}
