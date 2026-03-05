package repository

import (
	"basis-be/models"
	"gorm.io/gorm"
)

type APIKeyRepository interface {
	Create(apiKey *models.APIKey) error
	GetByID(id string) (*models.APIKey, error)
	GetByMerchantID(merchantID string) ([]models.APIKey, error)
	Delete(id string) error
	GetByKeyHash(keyHash string) (*models.APIKey, error)
}

type GORMAPIKeyRepository struct {
	db *gorm.DB
}

func NewGORMAPIKeyRepository(db *gorm.DB) *GORMAPIKeyRepository {
	return &GORMAPIKeyRepository{db: db}
}

func (r *GORMAPIKeyRepository) Create(apiKey *models.APIKey) error {
	return r.db.Create(apiKey).Error
}

func (r *GORMAPIKeyRepository) GetByID(id string) (*models.APIKey, error) {
	var apiKey models.APIKey
	if err := r.db.First(&apiKey, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &apiKey, nil
}

func (r *GORMAPIKeyRepository) GetByMerchantID(merchantID string) ([]models.APIKey, error) {
	var apiKeys []models.APIKey
	if err := r.db.Find(&apiKeys, "merchant_id = ?", merchantID).Error; err != nil {
		return nil, err
	}
	return apiKeys, nil
}

func (r *GORMAPIKeyRepository) Delete(id string) error {
	// For API keys, we revoke instead of delete
	return r.db.Model(&models.APIKey{}).Where("id = ?", id).Update("revoked_at", gorm.Expr("datetime('now')")).Error
}

func (r *GORMAPIKeyRepository) GetByKeyHash(keyHash string) (*models.APIKey, error) {
	var apiKey models.APIKey
	if err := r.db.First(&apiKey, "key_hash = ?", keyHash).Error; err != nil {
		return nil, err
	}
	return &apiKey, nil
}
