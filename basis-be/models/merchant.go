package models

import "gorm.io/gorm"

type MerchantStatus string

const (
	MerchantStatusActive     MerchantStatus = "active"
	MerchantStatusSuspended  MerchantStatus = "suspended"
	MerchantStatusOnboarding MerchantStatus = "onboarding"
)

type Merchant struct {
	Base
	Name             string         `gorm:"not null" json:"name"`
	Slug             string         `gorm:"uniqueIndex;not null" json:"slug"`
	LogoURL          string         `json:"logo_url"`
	Status           MerchantStatus `gorm:"not null;default:'onboarding'" json:"status"`
	Branding         string         `json:"branding"` // JSONB configuration
	PlaidCredentials string         `json:"-"`        // Encrypted
	SpadeSettings    string         `json:"-"`        // JSONB configuration
}

func (m *Merchant) BeforeCreate(tx *gorm.DB) (err error) {
	if m.ID == "" {
		m.ID = GeneratePrefixedID("mer")
	}
	return
}
