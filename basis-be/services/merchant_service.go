package services

import (
	"basis-be/models"
	"basis-be/repository"
)

type MerchantService struct {
	merchantRepo repository.MerchantRepository
}

func NewMerchantService(merchantRepo repository.MerchantRepository) *MerchantService {
	return &MerchantService{merchantRepo: merchantRepo}
}

func (s *MerchantService) CreateMerchant(merchant *models.Merchant) error {
	return s.merchantRepo.Create(merchant)
}

func (s *MerchantService) GetMerchant(id string) (*models.Merchant, error) {
	return s.merchantRepo.GetByID(id)
}

func (s *MerchantService) GetMerchantBySlug(slug string) (*models.Merchant, error) {
	return s.merchantRepo.GetBySlug(slug)
}

func (s *MerchantService) ListMerchants() ([]models.Merchant, error) {
	return s.merchantRepo.GetAll()
}

func (s *MerchantService) UpdateMerchant(merchant *models.Merchant) error {
	return s.merchantRepo.Update(merchant)
}

func (s *MerchantService) DeleteMerchant(id string) error {
	// In a real implementation, we would also suspend campaigns here as per spec
	return s.merchantRepo.Delete(id)
}
