package integration

import (
	"basis-be/app"
	"basis-be/config"
	"log"
	"os"
	"testing"

	"github.com/stretchr/testify/suite"
)

type IntegrationTestSuite struct {
	suite.Suite
	App *app.App
}

func (s *IntegrationTestSuite) SetupSuite() {
	// Set test environment variables
	os.Setenv("PORT", "8081")
	os.Setenv("DB_PATH", "test_basis.db")
	os.Setenv("JWT_SECRET", "test_secret")

	// Initialize App (This also migrates the test DB)
	s.App = app.NewApp()
}

func (s *IntegrationTestSuite) TearDownSuite() {
	// Close any open connections if needed and cleanup the test DB file
	if err := os.Remove(config.AppConfig.DBPath); err != nil {
		log.Printf("Warning: Could not remove test database file: %v", err)
	}
}

func TestIntegrationSuite(t *testing.T) {
	suite.Run(t, new(IntegrationTestSuite))
}
