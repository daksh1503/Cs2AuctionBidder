package auth

import (
	"github.com/auctionproject/backend/internal/repository"
	"github.com/auctionproject/backend/internal/services/auth"
	"github.com/auctionproject/backend/internal/utils"
	"github.com/gofiber/fiber/v2"
)

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type LoginResponse struct {
	User  interface{} `json:"user"`
	Token string      `json:"token"`
}

func Login(c *fiber.Ctx) error {
	var req LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(utils.BadRequestResponse("Invalid request body"))
	}

	userRepo := repository.NewUserRepository()
	authService := auth.NewService(userRepo)

	user, token, err := authService.Login(req.Email, req.Password)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(utils.UnauthorizedResponse("Invalid credentials"))
	}

	// Remove password hash from response
	user.PasswordHash = ""

	return c.JSON(LoginResponse{
		User:  user,
		Token: token,
	})
}

