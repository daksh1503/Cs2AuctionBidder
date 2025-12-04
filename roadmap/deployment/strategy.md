# Deployment Strategy

## EC2 vs Cloud Run (Quick tradeoffs)

- **EC2**:
  - Pros: full control over Redis/Postgres co-location, lower latency in same VPC, granular networking
  - Cons: more ops overhead, manual scaling
- **Cloud Run**:
  - Pros: serverless autoscaling, simple deployments, pay-per-use
  - Cons: connection churn to Postgres (use Cloud SQL Proxy), less control over sticky sessions (use Redis for session coordination)

**Chosen Deployment Strategy:** Use **Cloud Run** as the primary compute platform.
- Serverless autoscaling for auction surge traffic
- Runs Go Fiber container extremely efficiently
- Pair with **Cloud SQL (Postgres)** and **Memorystore (Redis)**
- Use **Cloud Run revisions** for safe rollouts
- Optional: Move specific microservices to EC2 later only if you need custom networking or ultra-low latency specialized tuning or lower network latency.

