package models

import "gorm.io/gorm"

type WebhookStatus string

const (
	WebhookStatusActive   WebhookStatus = "active"
	WebhookStatusInactive WebhookStatus = "inactive"
)

type Webhook struct {
	Base
	MerchantID  string        `gorm:"index;not null" json:"merchant_id"`
	Name        string        `gorm:"not null" json:"name"`
	EndpointURL string        `gorm:"not null" json:"endpoint_url"`
	Secret      string        `gorm:"not null" json:"-"` // For signing payloads
	Events      string        `json:"events"`            // JSON encoded list of event types
	Status      WebhookStatus `gorm:"not null;default:'active'" json:"status"`
}

func (w *Webhook) BeforeCreate(tx *gorm.DB) (err error) {
	if w.ID == "" {
		w.ID = GeneratePrefixedID("whk")
	}
	return
}
