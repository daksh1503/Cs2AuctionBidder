# Core Features (MVP)

1. User registration / auth (email + optional OAuth)
2. Wallet: token balance, purchase tokens via Stripe
3. Listings: create CS2 skin listings (images, metadata, reserve price)
4. Auction scheduler: create auctions with start/end times (biweekly or custom)
5. Realtime bidding: websocket/gRPC streaming, optimistic UI updates
6. Redis cache for hot reads and leaderboards
7. PostgreSQL for durable storage (users, listings, auctions, bids, transactions)
8. Admin dashboard: start/stop auctions, moderation, payouts
9. Payment integration (Stripe) for subscriptions & tokens
10. Basic fraud detection (rate limiting, bid validation)

