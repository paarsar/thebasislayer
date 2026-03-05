package repository

import (
	"basis-be/models"
	"gorm.io/gorm"
)

type CustomerRepository interface {
	Create(customer *models.Customer) error
	GetByID(id string) (*models.Customer, error)
	GetByMerchantID(merchantID string, page, limit int, query string) ([]models.Customer, int64, error)
	Update(customer *models.Customer) error
	Delete(id string) error
}

type GORMCustomerRepository struct {
	db *gorm.DB
}

func NewGORMCustomerRepository(db *gorm.DB) *GORMCustomerRepository {
	return &GORMCustomerRepository{db: db}
}

func (r *GORMCustomerRepository) Create(customer *models.Customer) error {
	return r.db.Create(customer).Error
}

func (r *GORMCustomerRepository) GetByID(id string) (*models.Customer, error) {
	var customer models.Customer
	if err := r.db.First(&customer, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &customer, nil
}

func (r *GORMCustomerRepository) GetByMerchantID(merchantID string, page, limit int, query string) ([]models.Customer, int64, error) {
	var customers []models.Customer
	var total int64

	db := r.db.Model(&models.Customer{}).Where("merchant_id = ?", merchantID)

	if query != "" {
		searchTerm := "%" + query + "%"
		db = db.Where("first_name LIKE ? OR last_name LIKE ? OR email LIKE ? OR external_id LIKE ?", searchTerm, searchTerm, searchTerm, searchTerm)
	}

	// Get total count for pagination
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	if err := db.Offset(offset).Limit(limit).Find(&customers).Error; err != nil {
		return nil, 0, err
	}

	return customers, total, nil
}

func (r *GORMCustomerRepository) Update(customer *models.Customer) error {
	return r.db.Save(customer).Error
}

func (r *GORMCustomerRepository) Delete(id string) error {
	return r.db.Delete(&models.Customer{}, "id = ?", id).Error
}
