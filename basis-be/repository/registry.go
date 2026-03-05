package repository

import "gorm.io/gorm"

// Registry holds all initialized repositories
type Registry struct {
	User     UserRepository
	Merchant MerchantRepository
	APIKey   APIKeyRepository
	Webhook  WebhookRepository
	Customer CustomerRepository
	Campaign CampaignRepository
}

// InitializeRepositories creates and returns a new Registry
func InitializeRepositories(db *gorm.DB) *Registry {
	return &Registry{
		User:     NewGORMUserRepository(db),
		Merchant: NewGORMMerchantRepository(db),
		APIKey:   NewGORMAPIKeyRepository(db),
		Webhook:  NewGORMWebhookRepository(db),
		Customer: NewGORMCustomerRepository(db),
		Campaign: NewGORMCampaignRepository(db),
	}
}
