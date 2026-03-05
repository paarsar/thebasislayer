package repository

import (
	"basis-be/models"
	"gorm.io/gorm"
)

type CampaignRepository interface {
	Create(campaign *models.Campaign) error
	GetByID(id string) (*models.Campaign, error)
	GetByMerchantID(merchantID string) ([]models.Campaign, error)
	Update(campaign *models.Campaign) error
	Delete(id string) error
}

type GORMCampaignRepository struct {
	db *gorm.DB
}

func NewGORMCampaignRepository(db *gorm.DB) *GORMCampaignRepository {
	return &GORMCampaignRepository{db: db}
}

func (r *GORMCampaignRepository) Create(campaign *models.Campaign) error {
	return r.db.Create(campaign).Error
}

func (r *GORMCampaignRepository) GetByID(id string) (*models.Campaign, error) {
	var campaign models.Campaign
	if err := r.db.First(&campaign, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &campaign, nil
}

func (r *GORMCampaignRepository) GetByMerchantID(merchantID string) ([]models.Campaign, error) {
	var campaigns []models.Campaign
	if err := r.db.Where("merchant_id = ?", merchantID).Find(&campaigns).Error; err != nil {
		return nil, err
	}
	return campaigns, nil
}

func (r *GORMCampaignRepository) Update(campaign *models.Campaign) error {
	return r.db.Save(campaign).Error
}

func (r *GORMCampaignRepository) Delete(id string) error {
	return r.db.Delete(&models.Campaign{}, "id = ?", id).Error
}
