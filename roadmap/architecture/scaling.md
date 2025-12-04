# Scaling & Performance

- Redis cluster in front of Postgres for hot reads: current highest bid, top bidders, leaderboards
- Use Redis Pub/Sub or Redis Streams for broadcasting new-best-bid events across instances
- Horizontal scale of stateless backend behind LB
- Database scaling: read replicas for reporting, partitioning recent/archived auctions
- Use connection pooling and queue writes for bursts (but ensure ordering/consistency)

---

## Consistency & Ordering

Strong ordering of bids per auction is crucial. Strategies:

1. Single logical leader per auction (pin auctions to a specific instance via consistent hashing) to serialize bids
2. Use Redis as first-writer: `WATCH`/`MULTI` or LUA scripts to atomically update highest bid and publish event; then persist to Postgres asynchronously
3. Or use a queue (Kafka) with single partition per auction to guarantee ordering

