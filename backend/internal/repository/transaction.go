package repository

import (
	"github.com/auctionproject/backend/internal/database"
	"github.com/auctionproject/backend/internal/models"
)

type TransactionRepository struct{}

func NewTransactionRepository() *TransactionRepository {
	return &TransactionRepository{}
}

func (r *TransactionRepository) Create(transaction *models.Transaction) error {
	return database.DB.Create(transaction).Error
}

func (r *TransactionRepository) GetByUserID(userID uint) ([]models.Transaction, error) {
	var transactions []models.Transaction
	err := database.DB.Where("user_id = ?", userID).
		Order("created_at DESC").
		Find(&transactions).Error
	return transactions, err
}

func (r *TransactionRepository) GetByProviderTxnID(providerTxnID string) (*models.Transaction, error) {
	var transaction models.Transaction
	err := database.DB.Where("provider_txn_id = ?", providerTxnID).First(&transaction).Error
	if err != nil {
		return nil, err
	}
	return &transaction, nil
}

func (r *TransactionRepository) Update(transaction *models.Transaction) error {
	return database.DB.Save(transaction).Error
}

