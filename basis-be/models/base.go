package models

import (
	"fmt"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// GeneratePrefixedID creates a UUID with the given prefix (e.g., "usr_")
func GeneratePrefixedID(prefix string) string {
	return fmt.Sprintf("%s_%s", prefix, uuid.New().String())
}

// Base contains common fields for all models
type Base struct {
	ID        string         `gorm:"primaryKey" json:"id"`
	CreatedAt int64          `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt int64          `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}
