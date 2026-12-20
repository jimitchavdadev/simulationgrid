# Development and Setup — SimulationGrid: Distributed Simulation Platform (R05)

**Verification Status:** `IMPLEMENTED AND VERIFIED`

## 1. Environment Variables (`.env.example`)
- `DATABASE_URL`
- `REDIS_ADDR`
- `API_PORT`
- `NEXT_PUBLIC_API_URL`

## 2. Setup Instructions (from `README.md`)
# SimulationGrid: Distributed Simulation Platform

Distributed computational simulation scheduler, worker pool registry, resource-limit enforcement, run logs, artifact catalog, and Prometheus metrics exporter.

## Stack
- **Backend**: Go (`net/http`, `database/sql`, `lib/pq`), Prometheus `/metrics`
- **Frontend**: Next.js 15, React 19, TypeScript
- **Data & Infrastructure**: PostgreSQL, Redis, Kubernetes Deployment (`k8s/deployment.yaml`), Docker Compose
- **Testing**: `go test`, Playwright

## Local Setup
1. Start PostgreSQL and Redis:
   ```bash
   docker compose -f docker-compose.yml -f docker-compose.host.yml up -d
   ```
2. Start the Go API:
   ```bash
   cd backend && go run .
   ```
3. Start the Next.js UI:
   ```bash
   cd frontend && npm install && npm run dev
   ```

