package models

import (
	"time"

	"gorm.io/gorm"
)

type APIKey struct {
	gorm.Model
	KeyID          string `gorm:"size:32;uniqueIndex;not null"`
	OrganizationID uint   `gorm:"not null;index"`
	ApplicationID  uint   `gorm:"not null;index;uniqueIndex:idx_app_key_name"`
	CreatedBy      uint   `gorm:"not null;index"`
	Name           string `gorm:"size:100;not null;uniqueIndex:idx_app_key_name"`
	Environment    string `gorm:"size:20;not null"`
	KeyPrefix      string `gorm:"size:16;not null"`
	LastFour       string `gorm:"size:4;not null"`
	KeyHash        string `gorm:"size:64;uniqueIndex;not null" json:"-"`
	LastUsedAt     *time.Time
	Revoked        bool `gorm:"default:false;not null"`
}
