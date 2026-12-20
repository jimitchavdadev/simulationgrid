# Business Logic and Workflows — SimulationGrid: Distributed Simulation Platform (R05)

**Verification Status:** `IMPLEMENTED AND VERIFIED`

## 1. Core Domain Workflows
```mermaid
sequenceDiagram
    participant U as User
    participant FE as Frontend
    participant API as Backend API
    participant DB as Database
    U->>FE: Submit domain action / query
    FE->>API: HTTP Request (JSON)
    API->>API: Validate & compute domain rules
    API->>DB: Persist / Query state
    DB-->>API: Rows / Result
    API-->>FE: JSON Response
    FE-->>U: Updated UI state
```

## 2. Implemented Feature Summary
# Project Status — SimulationGrid (R05)

- **Status**: COMPLETED
- **Category**: 12. Research & Scientific Computing
- **Directory**: `R/simulationgrid`

## Implemented & Verified
- PostgreSQL schema (`workers`, `experiments`, `simulation_jobs`) with initial cluster nodes and seed runs.
- Go REST API (`backend/main.go`) with `/api/health`, `/api/overview`, `/api/experiments`, `/api/jobs/schedule`, `/api/workers/register`, and Prometheus `/metrics`.
- Next.js 15 + React 19 dashboard (`frontend/src/app/page.tsx`) for submitting experiments, scheduling runs onto eligible cluster workers, comparing convergence error & duration, and inspecting run logs.
- Kubernetes manifest (`k8s/deployment.yaml`) and Docker Compose setup.
- `go test -v ./...` (`2 passed`).

