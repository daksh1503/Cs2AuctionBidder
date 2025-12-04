package listings

import (
	"github.com/auctionproject/backend/internal/repository"
	"github.com/auctionproject/backend/internal/utils"
	"github.com/gofiber/fiber/v2"
)

func List(c *fiber.Ctx) error {
	userID, ok := c.Locals("userID").(uint)
	if !ok {
		return c.Status(401).JSON(utils.UnauthorizedResponse("User not authenticated"))
	}

	listingRepo := repository.NewListingRepository()
	listings, err := listingRepo.GetBySellerID(userID)
	if err != nil {
		return c.Status(500).JSON(utils.InternalServerResponse("Failed to fetch listings"))
	}

	return c.JSON(fiber.Map{
		"listings": listings,
		"count":    len(listings),
	})
}

