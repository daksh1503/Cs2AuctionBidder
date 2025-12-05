package auth

import (
	"github.com/auctionproject/backend/internal/repository"
	"github.com/auctionproject/backend/internal/utils"
	"github.com/gofiber/fiber/v2"
)

// Me returns the current authenticated user's information
func Me(c *fiber.Ctx) error {
	userID, ok := c.Locals("userID").(uint)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(utils.UnauthorizedResponse("User not authenticated"))
	}

	userRepo := repository.NewUserRepository()
	user, err := userRepo.GetByID(userID)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(utils.NotFoundResponse("User not found"))
	}

	// Remove sensitive information
	user.PasswordHash = ""
	user.GoogleID = ""

	return c.JSON(user)
}

