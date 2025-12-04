package auth

import (
	"github.com/auctionproject/backend/internal/repository"
	"github.com/auctionproject/backend/internal/services/auth"
	"github.com/auctionproject/backend/internal/utils"
	"github.com/gofiber/fiber/v2"
)

type RegisterRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8"`
}

type RegisterResponse struct {
	User  interface{} `json:"user"`
	Token string      `json:"token"`
}

func Register(c *fiber.Ctx) error {
	var req RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(utils.BadRequestResponse("Invalid request body"))
	}

	// TODO: Add validation
	if req.Email == "" || req.Password == "" {
		return c.Status(fiber.StatusBadRequest).JSON(utils.BadRequestResponse("Email and password are required"))
	}

	userRepo := repository.NewUserRepository()
	authService := auth.NewService(userRepo)

	user, token, err := authService.Register(req.Email, req.Password)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(utils.BadRequestResponse(err.Error()))
	}

	// Remove password hash from response
	user.PasswordHash = ""

	return c.Status(fiber.StatusCreated).JSON(RegisterResponse{
		User:  user,
		Token: token,
	})
}

