# Redis Architecture (Detailed)

Redis acts as the realtime engine of the platform with four critical roles:

1. **Caching Hot Auction Data** — highest bid, bidder, status, countdown, leaderboards.
2. **Atomic Bid Updates via LUA Scripts** — ensures perfect bid ordering, prevents race conditions, guarantees consistency.
3. **Pub/Sub Fanout** — broadcasts new bids to all Cloud Run instances for global WebSocket sync.
4. **Timers & TTL Management** — auction end timers, soft-close extensions, countdown keys.

Cloud Run instances connect to **Memorystore Redis** via VPC Connector for low-latency, secure access.

