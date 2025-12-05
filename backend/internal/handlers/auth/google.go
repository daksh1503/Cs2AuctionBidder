package auth

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"github.com/auctionproject/backend/internal/config"
	"github.com/auctionproject/backend/internal/repository"
	"github.com/auctionproject/backend/internal/services/auth"
	"github.com/auctionproject/backend/internal/utils"
	"github.com/gofiber/fiber/v2"
)

type GoogleUserInfo struct {
	ID            string `json:"id"`
	Email         string `json:"email"`
	VerifiedEmail bool   `json:"verified_email"`
	Name          string `json:"name"`
	Picture       string `json:"picture"`
}

// GoogleAuth initiates the Google OAuth flow
func GoogleAuth(c *fiber.Ctx) error {
	cfg := config.AppConfig.GoogleOAuth
	
	if cfg.ClientID == "" {
		return c.Status(fiber.StatusInternalServerError).JSON(
			utils.ErrorResponse(fiber.StatusInternalServerError, "Google OAuth not configured"),
		)
	}

	// Build Google OAuth URL
	authURL := fmt.Sprintf(
		"https://accounts.google.com/o/oauth2/v2/auth?client_id=%s&redirect_uri=%s&response_type=code&scope=openid email profile&access_type=offline&prompt=consent",
		cfg.ClientID,
		url.QueryEscape(cfg.RedirectURL),
	)

	return c.Redirect(authURL)
}

// GoogleCallback handles the OAuth callback from Google
func GoogleCallback(c *fiber.Ctx) error {
	code := c.Query("code")
	if code == "" {
		// Redirect to frontend with error
		cfg := config.AppConfig.GoogleOAuth
		errorURL := fmt.Sprintf("%s/auth/callback?error=authorization_failed", cfg.FrontendURL)
		return c.Redirect(errorURL)
	}

	cfg := config.AppConfig.GoogleOAuth

	// Exchange code for access token
	tokenURL := "https://oauth2.googleapis.com/token"
	data := url.Values{}
	data.Set("code", code)
	data.Set("client_id", cfg.ClientID)
	data.Set("client_secret", cfg.ClientSecret)
	data.Set("redirect_uri", cfg.RedirectURL)
	data.Set("grant_type", "authorization_code")

	resp, err := http.PostForm(tokenURL, data)
	if err != nil {
		errorURL := fmt.Sprintf("%s/auth/callback?error=token_exchange_failed", cfg.FrontendURL)
		return c.Redirect(errorURL)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		errorURL := fmt.Sprintf("%s/auth/callback?error=token_exchange_failed", cfg.FrontendURL)
		return c.Redirect(errorURL)
	}

	var tokenResp struct {
		AccessToken string `json:"access_token"`
		Error       string `json:"error"`
	}

	if err := json.Unmarshal(body, &tokenResp); err != nil {
		errorURL := fmt.Sprintf("%s/auth/callback?error=token_exchange_failed", cfg.FrontendURL)
		return c.Redirect(errorURL)
	}

	if tokenResp.Error != "" {
		errorURL := fmt.Sprintf("%s/auth/callback?error=%s", cfg.FrontendURL, url.QueryEscape(tokenResp.Error))
		return c.Redirect(errorURL)
	}

	// Get user info from Google
	userInfo, err := getGoogleUserInfo(tokenResp.AccessToken)
	if err != nil {
		errorURL := fmt.Sprintf("%s/auth/callback?error=user_info_failed", cfg.FrontendURL)
		return c.Redirect(errorURL)
	}

	// Authenticate or register user
	userRepo := repository.NewUserRepository()
	authService := auth.NewService(userRepo)

	_, token, err := authService.AuthenticateGoogleUser(userInfo.ID, userInfo.Email, userInfo.Name)
	if err != nil {
		errorURL := fmt.Sprintf("%s/auth/callback?error=%s", cfg.FrontendURL, url.QueryEscape(err.Error()))
		return c.Redirect(errorURL)
	}

	// Redirect to frontend with token as query parameter
	successURL := fmt.Sprintf("%s/auth/callback?token=%s", cfg.FrontendURL, url.QueryEscape(token))
	return c.Redirect(successURL)
}

func getGoogleUserInfo(accessToken string) (*GoogleUserInfo, error) {
	req, err := http.NewRequest("GET", "https://www.googleapis.com/oauth2/v2/userinfo", nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", accessToken))

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var userInfo GoogleUserInfo
	if err := json.Unmarshal(body, &userInfo); err != nil {
		return nil, err
	}

	return &userInfo, nil
}

