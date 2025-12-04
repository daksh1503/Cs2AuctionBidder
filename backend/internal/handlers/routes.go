package handlers

import (
	"github.com/auctionproject/backend/internal/handlers/admin"
	"github.com/auctionproject/backend/internal/handlers/auctions"
	authHandlers "github.com/auctionproject/backend/internal/handlers/auth"
	"github.com/auctionproject/backend/internal/handlers/listings"
	"github.com/auctionproject/backend/internal/handlers/wallet"
	"github.com/auctionproject/backend/internal/middleware"
	"github.com/gofiber/fiber/v2"
)

func SetupRoutes(app *fiber.App) {
	// Public routes
	api := app.Group("/api/v1")
	
	// Auth routes (public)
	auth := api.Group("/auth")
	auth.Post("/register", authHandlers.Register)
	auth.Post("/login", authHandlers.Login)

	// Protected routes
	protected := api.Group("", middleware.AuthMiddleware())
	
	// Auctions
	auctionRoutes := protected.Group("/auctions")
	auctionRoutes.Get("/", auctions.List)
	auctionRoutes.Get("/:id", auctions.Get)
	auctionRoutes.Post("/:id/bid", auctions.Bid)

	// Listings
	listingRoutes := protected.Group("/listings")
	listingRoutes.Post("/", listings.Create)
	listingRoutes.Get("/", listings.List)
	listingRoutes.Get("/:id", listings.Get)

	// Wallet
	walletRoutes := protected.Group("/wallet")
	walletRoutes.Get("/balance", wallet.GetBalance)
	walletRoutes.Post("/purchase-tokens", wallet.PurchaseTokens)

	// Transactions
	protected.Get("/users/:id/transactions", wallet.GetTransactions)

	// Admin routes
	adminRoutes := protected.Group("/admin", middleware.AdminMiddleware())
	adminRoutes.Post("/auctions", admin.CreateAuction)
	adminRoutes.Patch("/auctions/:id/status", admin.UpdateAuctionStatus)
}

