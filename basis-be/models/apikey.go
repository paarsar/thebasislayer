package models

import "gorm.io/gorm"

type APIKey struct {
	Base
	MerchantID  string  `gorm:"index;not null" json:"merchant_id"`
	Name        string  `gorm:"not null" json:"name"`
	KeyHash     string  `gorm:"uniqueIndex;not null" json:"-"`
	SecretHash  string  `gorm:"not null" json:"-"`
	Description string  `json:"description"`
	LastUsedAt  int64   `json:"last_used_at"`
	RevokedAt   *int64  `json:"revoked_at"`
}

func (k *APIKey) BeforeCreate(tx *gorm.DB) (err error) {
	if k.ID == "" {
		k.ID = GeneratePrefixedID("key")
	}
	return
}
