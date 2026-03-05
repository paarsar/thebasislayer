package models

import "gorm.io/gorm"

type Award struct {
	Base
	TransactionID string  `gorm:"index;not null" json:"transaction_id"`
	PolicyID      string  `gorm:"index;not null" json:"policy_id"`
	AwardAmount   float64 `gorm:"type:numeric;not null" json:"award_amount"`
	Timestamp     int64   `gorm:"not null" json:"timestamp"`
}

func (a *Award) BeforeCreate(tx *gorm.DB) (err error) {
	if a.ID == "" {
		a.ID = GeneratePrefixedID("awd")
	}
	return
}
