package websocket

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/websocket/v2"
)

var upgrader = websocket.FiberUpgrader{
	CheckOrigin: func(c *fiber.Ctx) bool {
		// TODO: Add proper origin checking
		return true
	},
}

func HandleWebSocket(hub *Hub) fiber.Handler {
	return websocket.New(func(c *websocket.Conn) {
		// TODO: Extract userID and auctionID from query params or auth
		userID := uint(0) // Placeholder
		auctionID := uint(0) // Placeholder

		client := &Client{
			Conn:      c,
			UserID:    userID,
			AuctionID: auctionID,
			Send:      make(chan []byte, 256),
		}

		hub.register <- client

		// Start goroutines for reading and writing
		go client.writePump()
		client.readPump(hub)
	}, upgrader)
}

func (c *Client) readPump(hub *Hub) {
	defer func() {
		hub.unregister <- c
		c.Conn.Close()
	}()

	for {
		_, message, err := c.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket error: %v", err)
			}
			break
		}

		// TODO: Handle incoming messages (bid requests, etc.)
		_ = message
	}
}

func (c *Client) writePump() {
	defer c.Conn.Close()

	for {
		select {
		case message, ok := <-c.Send:
			if !ok {
				c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			if err := c.Conn.WriteMessage(websocket.TextMessage, message); err != nil {
				log.Printf("WebSocket write error: %v", err)
				return
			}
		}
	}
}

