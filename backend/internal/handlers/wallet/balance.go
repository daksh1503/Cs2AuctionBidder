package wallet

import (
	"github.com/auctionproject/backend/internal/repository"
	"github.com/auctionproject/backend/internal/utils"
	"github.com/gofiber/fiber/v2"
)

func GetBalance(c *fiber.Ctx) error {
	userID, ok := c.Locals("userID").(uint)
	if !ok {
		return c.Status(401).JSON(utils.UnauthorizedResponse("User not authenticated"))
	}

	userRepo := repository.NewUserRepository()
	user, err := userRepo.GetByID(userID)
	if err != nil {
		return c.Status(404).JSON(utils.NotFoundResponse("User not found"))
	}

	return c.JSON(fiber.Map{
		"balance_tokens": user.WalletBalanceTokens,
		"user_id":        user.ID,
	})
}

