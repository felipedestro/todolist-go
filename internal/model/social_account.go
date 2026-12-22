// Package model
package model

import "time"

type SocialAccount struct {
	ID         uint      `gorm:"primaryKey"`
	UserID     uint      `gorm:"not null"`
	Provider   string    `gorm:"not null;uniqueIndex:idx_provider_account"`
	ProviderID string    `gorm:"not null;uniqueIndex:idx_provider_account"`
	User       User      `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	CreatedAt  time.Time `gorm:"autoCreateTime"`
	UpdatedAt  time.Time `gorm:"autoUpdateTime"`
}
