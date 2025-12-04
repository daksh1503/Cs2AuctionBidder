# Deployment Plan (12-week example)

**Week 0:** Project planning, wireframes, infra choices

**Weeks 1-3 (MVP backend & DB):**
- Data model + migrations
- Auth, user & wallet
- Listing creation
- Basic admin

**Weeks 4-6 (Realtime & auction core):**
- WebSocket endpoints
- Redis pub/sub flow
- Place bid + immediate leaderboard
- Auction scheduler + worker to close auctions

**Weeks 7-8 (Payments + subscription):**
- Stripe integration for tokens + subscriptions
- Wallet operations & transaction history

**Weeks 9-10 (Hardening):**
- Anti-fraud, rate limits, logging
- Tests (unit + integration)

**Weeks 11-12 (Deploy & scale):**
- Choose EC2 or Cloud Run and deploy
- Load testing & monitoring
- Launch beta

