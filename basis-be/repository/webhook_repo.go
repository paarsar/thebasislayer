package repository

import (
	"basis-be/models"
	"gorm.io/gorm"
)

type WebhookRepository interface {
	Create(webhook *models.Webhook) error
	GetByID(id string) (*models.Webhook, error)
	GetByMerchantID(merchantID string) ([]models.Webhook, error)
	Update(webhook *models.Webhook) error
	Delete(id string) error
}

type GORMWebhookRepository struct {
	db *gorm.DB
}

func NewGORMWebhookRepository(db *gorm.DB) *GORMWebhookRepository {
	return &GORMWebhookRepository{db: db}
}

func (r *GORMWebhookRepository) Create(webhook *models.Webhook) error {
	return r.db.Create(webhook).Error
}

func (r *GORMWebhookRepository) GetByID(id string) (*models.Webhook, error) {
	var webhook models.Webhook
	if err := r.db.First(&webhook, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &webhook, nil
}

func (r *GORMWebhookRepository) GetByMerchantID(merchantID string) ([]models.Webhook, error) {
	var webhooks []models.Webhook
	if err := r.db.Find(&webhooks, "merchant_id = ?", merchantID).Error; err != nil {
		return nil, err
	}
	return webhooks, nil
}

func (r *GORMWebhookRepository) Update(webhook *models.Webhook) error {
	return r.db.Save(webhook).Error
}

func (r *GORMWebhookRepository) Delete(id string) error {
	return r.db.Delete(&models.Webhook{}, "id = ?", id).Error
}
