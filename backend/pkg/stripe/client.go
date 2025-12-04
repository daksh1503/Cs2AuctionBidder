package stripe

import (
	"github.com/auctionproject/backend/internal/config"
	"github.com/stripe/stripe-go/v76"
	"github.com/stripe/stripe-go/v76/paymentintent"
)

type Client struct {
	apiKey string
}

func NewClient() *Client {
	return &Client{
		apiKey: config.AppConfig.Stripe.SecretKey,
	}
}

func (c *Client) CreatePaymentIntent(amount int64, currency string, metadata map[string]string) (*stripe.PaymentIntent, error) {
	stripe.Key = c.apiKey

	params := &stripe.PaymentIntentParams{
		Amount:   stripe.Int64(amount),
		Currency: stripe.String(currency),
	}

	if metadata != nil {
		params.Metadata = metadata
	}

	pi, err := paymentintent.New(params)
	if err != nil {
		return nil, err
	}

	return pi, nil
}

func (c *Client) VerifyWebhookSignature(payload []byte, signature string) error {
	// TODO: Implement webhook signature verification
	return nil
}

