package repository

import (
	"basis-be/models"
	"gorm.io/gorm"
)

type UserRepository interface {
	Create(user *models.User) error
	GetByID(id string) (*models.User, error)
	GetByEmail(email string) (*models.User, error)
	GetByMerchantID(merchantID string) ([]models.User, error)
	Update(user *models.User) error
	Delete(id string) error
}

type GORMUserRepository struct {
	db *gorm.DB
}

func NewGORMUserRepository(db *gorm.DB) *GORMUserRepository {
	return &GORMUserRepository{db: db}
}

func (r *GORMUserRepository) Create(user *models.User) error {
	return r.db.Create(user).Error
}

func (r *GORMUserRepository) GetByID(id string) (*models.User, error) {
	var user models.User
	if err := r.db.First(&user, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *GORMUserRepository) GetByEmail(email string) (*models.User, error) {
	var user models.User
	if err := r.db.First(&user, "email = ?", email).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *GORMUserRepository) GetByMerchantID(merchantID string) ([]models.User, error) {
	var users []models.User
	if err := r.db.Where("merchant_id = ? AND type = ?", merchantID, models.UserTypeMerchantAdmin).Find(&users).Error; err != nil {
		return nil, err
	}
	return users, nil
}

func (r *GORMUserRepository) Update(user *models.User) error {
	return r.db.Save(user).Error
}

func (r *GORMUserRepository) Delete(id string) error {
	return r.db.Delete(&models.User{}, "id = ?", id).Error
}
