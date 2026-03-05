package models

import "gorm.io/gorm"

type LinkedAccount struct {
	Base
	MerchantID         string `gorm:"index;not null" json:"merchant_id"`
	CustomerID         string `gorm:"index;not null" json:"customer_id"`
	PlaidAccessToken   string `gorm:"not null" json:"-"`
	PlaidItemID        string `gorm:"index;not null" json:"plaid_item_id"`
	MaskedAccountNumber string `json:"masked_account_number"`
}

func (l *LinkedAccount) BeforeCreate(tx *gorm.DB) (err error) {
	if l.ID == "" {
		l.ID = GeneratePrefixedID("acc")
	}
	return
}
