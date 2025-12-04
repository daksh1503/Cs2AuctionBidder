# Auction Platform Backend

Realtime auction platform backend built with Go (Fiber), PostgreSQL, and Redis.

## Features

- **Authentication**: JWT-based authentication with user registration and login
- **Auctions**: Create and manage time-boxed auctions
- **Realtime Bidding**: WebSocket support for realtime bid updates
- **Redis Integration**: Caching and pub/sub for low-latency bid broadcasting
- **Wallet System**: Token-based wallet with Stripe integration
- **Admin Features**: Admin endpoints for auction management

## Tech Stack

- **Framework**: Go 1.21 with Fiber v2
- **Database**: PostgreSQL with GORM
- **Cache/Pub-Sub**: Redis
- **WebSocket**: Fiber WebSocket
- **Authentication**: JWT
- **Payments**: Stripe

## Project Structure

```
backend/
├── cmd/server/          # Application entry point
├── internal/
│   ├── config/          # Configuration management
│   ├── database/        # Database connections
│   ├── models/          # Data models
│   ├── handlers/        # HTTP handlers
│   ├── services/        # Business logic
│   ├── repository/      # Data access layer
│   ├── websocket/       # WebSocket handlers
│   ├── middleware/      # HTTP middleware
│   ├── redis/           # Redis operations
│   ├── utils/           # Utility functions
│   └── workers/         # Background workers
├── pkg/                 # Reusable packages
└── api/                 # API specifications
```

## Setup

### Prerequisites

- Go 1.21+
- PostgreSQL 15+
- Redis 7+

### Environment Variables

Copy `.env.example` to `.env` and configure:

```bash
cp .env.example .env
```

### Local Development with Docker

Start PostgreSQL and Redis:

```bash
docker-compose up -d
```

### Run Migrations

```bash
# TODO: Add migration commands
```

### Run the Server

```bash
go run cmd/server/main.go
```

The server will start on `http://localhost:8080`

## API Endpoints

### Authentication
- `POST /auth/register` - Register new user
- `POST /auth/login` - Login user

### Auctions
- `GET /auctions` - List auctions (query param: `status=upcoming|live|closed`)
- `GET /auctions/:id` - Get auction details
- `POST /auctions/:id/bid` - Place a bid (requires auth)

### Wallet
- `GET /wallet/balance` - Get wallet balance (requires auth)
- `GET /users/:id/transactions` - Get user transactions (requires auth)

## Development

### Running Tests

```bash
go test ./...
```

### Building

```bash
go build -o server ./cmd/server
```

### Docker Build

```bash
docker build -t auction-backend .
```

## Next Steps

1. Implement database migrations
2. Complete WebSocket authentication
3. Implement Redis LUA scripts for atomic bid operations
4. Add Stripe webhook handlers
5. Implement background workers for auction settlement
6. Add comprehensive error handling and validation
7. Write unit and integration tests

