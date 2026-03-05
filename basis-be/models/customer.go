package models

import "gorm.io/gorm"

type Customer struct {
	Base
	MerchantID string `gorm:"index;not null" json:"merchant_id"`
	ExternalID string `gorm:"index;not null" json:"external_id"` // CRM ID
	FirstName  string `json:"first_name"`
	LastName   string `json:"last_name"`
	Email      string `json:"email"`
}

func (c *Customer) BeforeCreate(tx *gorm.DB) (err error) {
	if c.ID == "" {
		c.ID = GeneratePrefixedID("cus")
	}
	return
}
