package wallet

import (
	"github.com/auctionproject/backend/internal/repository"
)

type Service struct {
	userRepo        *repository.UserRepository
	transactionRepo *repository.TransactionRepository
}

func NewService(userRepo *repository.UserRepository, transactionRepo *repository.TransactionRepository) *Service {
	return &Service{
		userRepo:        userRepo,
		transactionRepo: transactionRepo,
	}
}

func (s *Service) GetBalance(userID uint) (int64, error) {
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return 0, err
	}
	return user.WalletBalanceTokens, nil
}

func (s *Service) AddTokens(userID uint, amount int64) error {
	return s.userRepo.UpdateWalletBalance(userID, amount)
}

func (s *Service) DeductTokens(userID uint, amount int64) error {
	balance, err := s.GetBalance(userID)
	if err != nil {
		return err
	}
	if balance < amount {
		return ErrInsufficientFunds
	}
	return s.userRepo.UpdateWalletBalance(userID, -amount)
}

var ErrInsufficientFunds = &WalletError{Message: "Insufficient funds"}

type WalletError struct {
	Message string
}

func (e *WalletError) Error() string {
	return e.Message
}

