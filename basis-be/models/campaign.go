package models

import "gorm.io/gorm"

type CampaignStatus string

const (
	CampaignStatusActive CampaignStatus = "active"
	CampaignStatusPaused CampaignStatus = "paused"
)

type Campaign struct {
	Base
	MerchantID      string         `gorm:"index;not null" json:"merchant_id"`
	Name            string         `gorm:"not null" json:"name"`
	Status          CampaignStatus `gorm:"not null;default:'paused'" json:"status"`
	TotalBudget     float64        `gorm:"type:numeric" json:"total_budget"`
	CurrentExposure float64        `gorm:"type:numeric" json:"current_exposure"`
	StartDate       int64          `json:"start_date"`
	EndDate         int64          `json:"end_date"`
}

func (c *Campaign) BeforeCreate(tx *gorm.DB) (err error) {
	if c.ID == "" {
		c.ID = GeneratePrefixedID("cam")
	}
	return
}
