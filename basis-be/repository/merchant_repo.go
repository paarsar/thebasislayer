package repository

import (
	"basis-be/models"
	"gorm.io/gorm"
)

type MerchantRepository interface {
	Create(merchant *models.Merchant) error
	GetByID(id string) (*models.Merchant, error)
	GetBySlug(slug string) (*models.Merchant, error)
	GetAll() ([]models.Merchant, error)
	Update(merchant *models.Merchant) error
	Delete(id string) error
}

type GORMMerchantRepository struct {
	db *gorm.DB
}

func NewGORMMerchantRepository(db *gorm.DB) *GORMMerchantRepository {
	return &GORMMerchantRepository{db: db}
}

func (r *GORMMerchantRepository) Create(merchant *models.Merchant) error {
	return r.db.Create(merchant).Error
}

func (r *GORMMerchantRepository) GetByID(id string) (*models.Merchant, error) {
	var merchant models.Merchant
	if err := r.db.First(&merchant, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &merchant, nil
}

func (r *GORMMerchantRepository) GetBySlug(slug string) (*models.Merchant, error) {
	var merchant models.Merchant
	if err := r.db.First(&merchant, "slug = ?", slug).Error; err != nil {
		return nil, err
	}
	return &merchant, nil
}

func (r *GORMMerchantRepository) GetAll() ([]models.Merchant, error) {
	var merchants []models.Merchant
	if err := r.db.Find(&merchants).Error; err != nil {
		return nil, err
	}
	return merchants, nil
}

func (r *GORMMerchantRepository) Update(merchant *models.Merchant) error {
	return r.db.Save(merchant).Error
}

func (r *GORMMerchantRepository) Delete(id string) error {
	return r.db.Delete(&models.Merchant{}, "id = ?", id).Error
}
