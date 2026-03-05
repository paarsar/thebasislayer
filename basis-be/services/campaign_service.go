package services

import (
	"basis-be/models"
	"basis-be/repository"
)

type CampaignService struct {
	campaignRepo repository.CampaignRepository
}

func NewCampaignService(campaignRepo repository.CampaignRepository) *CampaignService {
	return &CampaignService{campaignRepo: campaignRepo}
}

func (s *CampaignService) CreateCampaign(campaign *models.Campaign) error {
	return s.campaignRepo.Create(campaign)
}

func (s *CampaignService) GetCampaign(id string) (*models.Campaign, error) {
	return s.campaignRepo.GetByID(id)
}

func (s *CampaignService) ListCampaignsByMerchant(merchantID string) ([]models.Campaign, error) {
	return s.campaignRepo.GetByMerchantID(merchantID)
}

func (s *CampaignService) UpdateCampaign(campaign *models.Campaign) error {
	return s.campaignRepo.Update(campaign)
}

func (s *CampaignService) DeleteCampaign(id string) error {
	return s.campaignRepo.Delete(id)
}
