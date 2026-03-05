package models

import "gorm.io/gorm"

type UserType string

const (
	UserTypeBasisOps      UserType = "BASIS_OPS"
	UserTypeMerchantAdmin UserType = "MERCHANT_ADMIN"
)

type User struct {
	Base
	MerchantID     *string  `gorm:"uniqueIndex:idx_merchant_email;index" json:"merchant_id"` // NULL for Basis Ops
	Email          string   `gorm:"uniqueIndex:idx_merchant_email;not null" json:"email"`
	PasswordHash   string   `gorm:"not null" json:"-"`
	FirstName      string   `json:"first_name"`
	LastName       string   `json:"last_name"`
	ProfilePicURL  string   `json:"profile_pic_url"`
	Type           UserType `gorm:"not null" json:"type"`
	LastLoginAt    int64    `json:"last_login_at"`
}

func (u *User) BeforeCreate(tx *gorm.DB) (err error) {
	if u.ID == "" {
		u.ID = GeneratePrefixedID("usr")
	}
	return
}
