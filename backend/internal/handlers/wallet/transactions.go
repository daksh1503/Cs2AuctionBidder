package wallet

import (
	"strconv"

	"github.com/auctionproject/backend/internal/repository"
	"github.com/auctionproject/backend/internal/utils"
	"github.com/gofiber/fiber/v2"
)

func GetTransactions(c *fiber.Ctx) error {
	userID, ok := c.Locals("userID").(uint)
	if !ok {
		return c.Status(401).JSON(utils.UnauthorizedResponse("User not authenticated"))
	}

	// Check if requesting own transactions or admin
	requestedUserID := userID
	if userIDParam := c.Params("id"); userIDParam != "" {
		parsedID, err := strconv.ParseUint(userIDParam, 10, 32)
		if err == nil {
			requestedUserID = uint(parsedID)
		}
		// TODO: Add admin check to allow viewing other users' transactions
	}

	transactionRepo := repository.NewTransactionRepository()
	transactions, err := transactionRepo.GetByUserID(requestedUserID)
	if err != nil {
		return c.Status(500).JSON(utils.InternalServerResponse("Failed to fetch transactions"))
	}

	return c.JSON(fiber.Map{
		"transactions": transactions,
		"count":        len(transactions),
	})
}

