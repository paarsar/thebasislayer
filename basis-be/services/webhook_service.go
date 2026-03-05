package services

import (
	"basis-be/models"
	"basis-be/repository"
	"crypto/rand"
	"encoding/hex"
)

type WebhookService struct {
	webhookRepo repository.WebhookRepository
}

func NewWebhookService(webhookRepo repository.WebhookRepository) *WebhookService {
	return &WebhookService{webhookRepo: webhookRepo}
}

func (s *WebhookService) CreateWebhook(webhook *models.Webhook) error {
	// Generate a secure secret for signing payloads
	secretBytes := make([]byte, 32)
	if _, err := rand.Read(secretBytes); err != nil {
		return err
	}
	webhook.Secret = hex.EncodeToString(secretBytes)
	return s.webhookRepo.Create(webhook)
}

func (s *WebhookService) ListWebhooks(merchantID string) ([]models.Webhook, error) {
	return s.webhookRepo.GetByMerchantID(merchantID)
}

func (s *WebhookService) UpdateWebhook(webhook *models.Webhook) error {
	return s.webhookRepo.Update(webhook)
}

func (s *WebhookService) DeleteWebhook(id string) error {
	return s.webhookRepo.Delete(id)
}
