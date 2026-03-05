package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

type Config struct {
	Port          string `mapstructure:"PORT"`
	DBPath        string `mapstructure:"DB_PATH"`
	JWTSecret     string `mapstructure:"JWT_SECRET"`
	PlaidClientID string `mapstructure:"PLAID_CLIENT_ID"`
	PlaidSecret   string `mapstructure:"PLAID_SECRET"`
	PlaidEnv      string `mapstructure:"PLAID_ENV"`
}

var AppConfig *Config

func LoadConfig() {
	// Load .env file if it exists
	if _, err := os.Stat(".env"); err == nil {
		if err := godotenv.Load(); err != nil {
			log.Printf("Warning: Error loading .env file: %v", err)
		}
	}

	viper.AutomaticEnv()

	// Set defaults
	viper.SetDefault("PORT", "8080")
	viper.SetDefault("DB_PATH", "basis.db")
	viper.SetDefault("JWT_SECRET", "basis_layer_secret_for_poc")
	viper.SetDefault("PLAID_ENV", "sandbox")

	AppConfig = &Config{
		Port:          viper.GetString("PORT"),
		DBPath:        viper.GetString("DB_PATH"),
		JWTSecret:     viper.GetString("JWT_SECRET"),
		PlaidClientID: viper.GetString("PLAID_CLIENT_ID"),
		PlaidSecret:   viper.GetString("PLAID_SECRET"),
		PlaidEnv:      viper.GetString("PLAID_ENV"),
	}
}
