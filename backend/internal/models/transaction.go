package models

import (
	"time"

	"gorm.io/gorm"
)

type TransactionType string

const (
	TransactionTypePurchase TransactionType = "purchase"
	TransactionTypeRefund   TransactionType = "refund"
	TransactionTypeBid     TransactionType = "bid"
	TransactionTypePayout  TransactionType = "payout"
)

type TransactionStatus string

const (
	TransactionStatusPending   TransactionStatus = "pending"
	TransactionStatusCompleted TransactionStatus = "completed"
	TransactionStatusFailed    TransactionStatus = "failed"
	TransactionStatusRefunded  TransactionStatus = "refunded"
)

type Transaction struct {
	ID           uint             `gorm:"primaryKey" json:"id"`
	UserID       uint             `gorm:"not null;index" json:"user_id"`
	User         User             `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Type         TransactionType  `gorm:"type:varchar(20);not null" json:"type"`
	Amount       int64            `gorm:"not null" json:"amount"` // In tokens or cents
	Status       TransactionStatus `gorm:"type:varchar(20);default:'pending'" json:"status"`
	ProviderTxnID string          `gorm:"type:varchar(255)" json:"provider_txn_id"` // Stripe payment intent ID
	Metadata     string           `gorm:"type:text" json:"metadata"` // Additional JSON metadata
	CreatedAt    time.Time        `json:"created_at"`
	UpdatedAt    time.Time        `json:"updated_at"`
	DeletedAt    gorm.DeletedAt   `gorm:"index" json:"-"`
}

