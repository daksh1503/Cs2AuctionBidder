# High-level Architecture

**Clients** (web/mobile) ↔ **API Gateway / Load Balancer** ↔ **Backend services** (HTTP + WebSocket) ↔ **Redis (cache & pub/sub)** ↔ **Postgres (primary DB)**

- Realtime layer: WebSockets (Socket.IO, Phoenix Channels, or raw WebSocket + STOMP) or gRPC streaming
- Event propagation: Redis Pub/Sub (or Redis Streams) for low-latency fan-out across app instances
- Persistent event log: write bids to Postgres and optionally an append-only event store (Kafka or Redis Streams) for replay
- Background workers: process auction close, settle winners, transfer items, notify users

