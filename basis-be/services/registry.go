package services

import (
	"basis-be/repository"
)

// Registry holds all initialized services
type Registry struct {
	Auth     *AuthService
	Merchant *MerchantService
	APIKey   *APIKeyService
	Webhook  *WebhookService
	Customer *CustomerService
	Campaign *CampaignService
}

// InitializeServices creates and returns a new Service Registry
func InitializeServices(repos *repository.Registry, jwtSecret string) *Registry {
	return &Registry{
		Auth:     NewAuthService(repos.User, jwtSecret),
		Merchant: NewMerchantService(repos.Merchant),
		APIKey:   NewAPIKeyService(repos.APIKey),
		Webhook:  NewWebhookService(repos.Webhook),
		Customer: NewCustomerService(repos.Customer),
		Campaign: NewCampaignService(repos.Campaign),
	}
}
