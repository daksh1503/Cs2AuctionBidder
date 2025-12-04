# Tech Stack Recommendations

- Backend: **Go (Fiber)** — optimized for realtime auctions
- Realtime: WebSocket using libraries above or gRPC for streaming
- Cache & Pub/Sub: **Redis (Memorystore) with LUA scripts + Pub/Sub fanout**
- Database: PostgreSQL (managed: Cloud SQL / RDS or self-managed on EC2)
- Payments: Stripe (subscriptions + one-time payments)
- Hosting:
  - **Cloud Run** (primary): serverless autoscaling, perfect for Go + containers
  - Managed Postgres (Cloud SQL)
  - Managed Redis (Memorystore)
  - Optional: EC2 later for specialized workloads
- CI/CD: GitHub Actions -> build, test, deploy (Terraform for infra)
- Monitoring: Prometheus + Grafana, plus Sentry for errors

