# APIs (Essential)

- `POST /auth/register`, `POST /auth/login`
- `GET /auctions?status=upcoming|live|closed`
- `POST /listings` (create listing)
- `POST /auctions` (admin create auction)
- `POST /auctions/{id}/bid` (HTTP fallback) & WebSocket `bid` message
- `POST /wallet/purchase-tokens` (stripe intent)
- `GET /wallet/balance`
- `GET /users/{id}/transactions`

