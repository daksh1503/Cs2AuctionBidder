package listings

import (
	"encoding/json"

	"github.com/auctionproject/backend/internal/models"
	"github.com/auctionproject/backend/internal/repository"
	"github.com/auctionproject/backend/internal/utils"
	"github.com/gofiber/fiber/v2"
)

type CreateListingRequest struct {
	SkinMetadata json.RawMessage `json:"skin_metadata"`
	Images       json.RawMessage `json:"images"`
	ReservePrice int64           `json:"reserve_price"`
}

func Create(c *fiber.Ctx) error {
	userID, ok := c.Locals("userID").(uint)
	if !ok {
		return c.Status(401).JSON(utils.UnauthorizedResponse("User not authenticated"))
	}

	var req CreateListingRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(utils.BadRequestResponse("Invalid request body"))
	}

	listing := &models.Listing{
		SellerID:     userID,
		SkinMetadata: req.SkinMetadata,
		Images:       req.Images,
		ReservePrice: req.ReservePrice,
		Status:       "draft",
	}

	listingRepo := repository.NewListingRepository()
	if err := listingRepo.Create(listing); err != nil {
		return c.Status(500).JSON(utils.InternalServerResponse("Failed to create listing"))
	}

	return c.Status(201).JSON(listing)
}

