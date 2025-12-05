package models

import (
	"time"

	"gorm.io/gorm"
)

type UserRole string

const (
	RoleUser  UserRole = "user"
	RoleAdmin UserRole = "admin"
)

type SubscriptionStatus string

const (
	SubscriptionFree     SubscriptionStatus = "free"
	SubscriptionPremium  SubscriptionStatus = "premium"
	SubscriptionLifetime SubscriptionStatus = "lifetime"
)

type User struct {
	ID                uint               `gorm:"primaryKey" json:"id"`
	Email             string             `gorm:"uniqueIndex;not null" json:"email"`
	PasswordHash      string             `gorm:"default:''" json:"-"` // Made optional for OAuth users
	GoogleID          string             `gorm:"uniqueIndex;default:null" json:"-"` // Google OAuth ID
	Role              UserRole           `gorm:"type:varchar(20);default:'user'" json:"role"`
	SubscriptionStatus SubscriptionStatus `gorm:"type:varchar(20);default:'free'" json:"subscription_status"`
	WalletBalanceTokens int64            `gorm:"default:0" json:"wallet_balance_tokens"`
	CreatedAt         time.Time          `json:"created_at"`
	UpdatedAt         time.Time          `json:"updated_at"`
	DeletedAt         gorm.DeletedAt     `gorm:"index" json:"-"`
}

