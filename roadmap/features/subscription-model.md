# Subscription & Token Model

- Free listing for sellers
- To bid:
  - Buy a subscription (monthly) which grants bidding rights, OR
  - Buy tokens (one-time). Each bid costs a small token fee or requires staking tokens when placing a bid.
- Wallet flows:
  - Purchase tokens via Stripe (or provider)
  - Token balance in DB; token operations are ACID: use DB transactions and optimistic locking
  - Use Redis for hot wallet balances but always persist authoritative changes to Postgres

