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
	// Redirect routes for backward compatibility (without /v1)
	app.Get("/api/auth/google", func(c *fiber.Ctx) error {
		return c.Redirect("/api/v1/auth/google", fiber.StatusMovedPermanently)
	})
	app.Get("/api/auth/google/callback", func(c *fiber.Ctx) error {
		// Preserve query parameters in redirect
		originalURL := c.OriginalURL()
		queryString := ""
		if idx := len("/api/auth/google/callback"); idx < len(originalURL) && originalURL[idx] == '?' {
			queryString = originalURL[idx:]
		}
		return c.Redirect("/api/v1/auth/google/callback"+queryString, fiber.StatusMovedPermanently)
	})

	// Public routes
	api := app.Group("/api/v1")
	
	// Auth routes (public)
	auth := api.Group("/auth")
	auth.Post("/register", authHandlers.Register)
	auth.Post("/login", authHandlers.Login)
	auth.Get("/google", authHandlers.GoogleAuth)
	auth.Get("/google/callback", authHandlers.GoogleCallback)

	// Protected routes
	protected := api.Group("", middleware.AuthMiddleware())
	
	// Auth (protected)
	protected.Get("/auth/me", authHandlers.Me)
	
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

