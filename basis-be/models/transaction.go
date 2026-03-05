package models

import "gorm.io/gorm"

type Transaction struct {
	Base
	TransactionID     string  `gorm:"uniqueIndex;not null" json:"transaction_id"` // Plaid ID
	CustomerID        string  `gorm:"index;not null" json:"customer_id"`
	MerchantID        string  `gorm:"index;not null" json:"merchant_id"`
	Amount            float64 `gorm:"type:numeric;not null" json:"amount"`
	MerchantRaw       string  `json:"merchant_raw"`
	MerchantCanonical string  `gorm:"index" json:"merchant_canonical"`
	Category          string  `json:"category"`
	Timestamp         int64   `gorm:"not null" json:"timestamp"`
	Source            string  `gorm:"not null;default:'plaid'" json:"source"`
}

func (t *Transaction) BeforeCreate(tx *gorm.DB) (err error) {
	if t.ID == "" {
		t.ID = GeneratePrefixedID("txn")
	}
	return
}
