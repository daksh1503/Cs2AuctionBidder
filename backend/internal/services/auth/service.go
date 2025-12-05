package auth

import (
	"errors"

	"github.com/auctionproject/backend/internal/models"
	"github.com/auctionproject/backend/internal/repository"
	"github.com/auctionproject/backend/internal/utils"
	"golang.org/x/crypto/bcrypt"
)

type Service struct {
	userRepo *repository.UserRepository
}

func NewService(userRepo *repository.UserRepository) *Service {
	return &Service{
		userRepo: userRepo,
	}
}

func (s *Service) Register(email, password string) (*models.User, string, error) {
	// Check if user exists
	existingUser, _ := s.userRepo.GetByEmail(email)
	if existingUser != nil {
		return nil, "", errors.New("user with this email already exists")
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, "", err
	}

	// Create user
	user := &models.User{
		Email:        email,
		PasswordHash: string(hashedPassword),
		Role:         models.RoleUser,
		SubscriptionStatus: models.SubscriptionFree,
		WalletBalanceTokens: 0,
	}

	if err := s.userRepo.Create(user); err != nil {
		return nil, "", err
	}

	// Generate token
	token, err := GenerateToken(user.ID, user.Email, string(user.Role))
	if err != nil {
		return nil, "", err
	}

	return user, token, nil
}

func (s *Service) Login(email, password string) (*models.User, string, error) {
	user, err := s.userRepo.GetByEmail(email)
	if err != nil {
		return nil, "", utils.ErrInvalidCredentials
	}

	// Check if user is OAuth-only (no password)
	if user.PasswordHash == "" {
		return nil, "", errors.New("this account uses Google OAuth. Please sign in with Google")
	}

	// Verify password
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, "", utils.ErrInvalidCredentials
	}

	// Generate token
	token, err := GenerateToken(user.ID, user.Email, string(user.Role))
	if err != nil {
		return nil, "", err
	}

	return user, token, nil
}

func (s *Service) AuthenticateGoogleUser(googleID, email, name string) (*models.User, string, error) {
	// Check if user exists with this Google ID
	user, err := s.userRepo.GetByGoogleID(googleID)
	if err == nil && user != nil {
		// User exists, generate token
		token, err := GenerateToken(user.ID, user.Email, string(user.Role))
		if err != nil {
			return nil, "", err
		}
		return user, token, nil
	}

	// Check if user exists with this email (but different auth method)
	existingUser, err := s.userRepo.GetByEmail(email)
	if err == nil && existingUser != nil {
		// User exists but without Google ID, link it
		existingUser.GoogleID = googleID
		if err := s.userRepo.Update(existingUser); err != nil {
			return nil, "", err
		}

		token, err := GenerateToken(existingUser.ID, existingUser.Email, string(existingUser.Role))
		if err != nil {
			return nil, "", err
		}
		return existingUser, token, nil
	}

	// Create new user
	user = &models.User{
		Email:        email,
		GoogleID:     googleID,
		PasswordHash: "", // No password for OAuth users
		Role:         models.RoleUser,
		SubscriptionStatus: models.SubscriptionFree,
		WalletBalanceTokens: 0,
	}

	if err := s.userRepo.Create(user); err != nil {
		return nil, "", err
	}

	// Generate token
	token, err := GenerateToken(user.ID, user.Email, string(user.Role))
	if err != nil {
		return nil, "", err
	}

	return user, token, nil
}

