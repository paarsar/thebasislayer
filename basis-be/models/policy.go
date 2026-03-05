package models

import "gorm.io/gorm"

type RuleType string

const (
	RuleTypeMerchantID MatchRuleType = "merchant_id_match"
	RuleTypeCategory   MatchRuleType = "category_match"
)

type MatchRuleType string

type Policy struct {
	Base
	CampaignID string  `gorm:"index;not null" json:"campaign_id"`
	RuleType   string  `gorm:"not null" json:"rule_type"`
	Formula    string  `gorm:"not null" json:"formula"`
	StartDate  int64   `json:"start_date"`
	EndDate    int64   `json:"end_date"`
}

func (p *Policy) BeforeCreate(tx *gorm.DB) (err error) {
	if p.ID == "" {
		p.ID = GeneratePrefixedID("pol")
	}
	return
}
