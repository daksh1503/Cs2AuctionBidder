package auctions

import (
	"strconv"

	"github.com/auctionproject/backend/internal/repository"
	"github.com/auctionproject/backend/internal/utils"
	"github.com/gofiber/fiber/v2"
)

func Get(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(400).JSON(utils.BadRequestResponse("Invalid auction ID"))
	}

	auctionRepo := repository.NewAuctionRepository()
	auction, err := auctionRepo.GetByID(uint(id))
	if err != nil {
		return c.Status(404).JSON(utils.NotFoundResponse("Auction not found"))
	}

	return c.JSON(auction)
}

