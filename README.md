# SimulationGrid — Distributed Simulation Platform

[![Go 1.23](https://img.shields.io/badge/Go-1.23-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Next.js 15](https://img.shields.io/badge/Next.js-15-000000?logo=nextdotjs&logoColor=white)](https://nextjs.org/)
[![PostgreSQL 16](https://img.shields.io/badge/PostgreSQL-16-4169E1?logo=postgresql&logoColor=white)](https://www.postgresql.org/)
[![Prometheus](https://img.shields.io/badge/Prometheus-%2Fmetrics-E6522C?logo=prometheus&logoColor=white)](https://prometheus.io/)

**SimulationGrid** (`R05`) is a distributed simulation scheduler, cluster worker registry, run-log inspector, and Prometheus metrics exporter built with **Go (`net/http`, `database/sql`, `lib/pq`)**, **PostgreSQL 16**, and **Next.js 15 (React 19 + TypeScript)**.

---

## Table of Contents

- [Problem & Value Proposition](#problem--value-proposition)
- [Key Capabilities](#key-capabilities)
- [Application Screenshots](#application-screenshots)
- [Technology Stack](#technology-stack)
- [System Architecture](#system-architecture)
- [Major Workflows](#major-workflows)
- [Database & Data Model](#database--data-model)
- [API Overview](#api-overview)
- [Directory Structure](#directory-structure)
- [Local Setup & Running](#local-setup--running)
- [Automated Testing & Verification](#automated-testing--verification)
- [Deployment](#deployment)
- [Known Limitations & Roadmap](#known-limitations--roadmap)
- [Documentation Index](#documentation-index)

---

## Problem & Value Proposition

Managing computational solver sweeps across heterogeneous cluster nodes requires matching CPU/slot constraints transactionally, tracking convergence errors across seeds, and exposing cluster telemetry. SimulationGrid provides:

- **Transactional Worker Matching**: Uses PostgreSQL row-level locking (`SELECT ... FOR UPDATE`) inside a transaction to match experiment CPU limits against online worker capacity (`cpu_cores >= cpu_limit AND active_slots < max_slots`).
- **Observability & Modularity**: Exports Prometheus-formatted `/metrics` (`simulationgrid_jobs_total`, `simulationgrid_workers_online`, `simulationgrid_avg_duration_ms`) alongside a modular Go backend and Next.js 15 UI.

---

## Key Capabilities

| Capability | Implementation |
|---|---|
| **Experiment Submission** | `POST /api/experiments`: Validates `name`, `solver` (`OpenFOAM-RANS`, `Stochastic-MC`, `MHD-FV`), `cpu_limit > 0`, `mem_mb >= 256`, `iterations > 0` |
| **Transactional Job Scheduling** | `POST /api/jobs/schedule`: Matches eligible worker via `FOR UPDATE`, computes deterministic duration & convergence error, records artifact URI & logs |
| **Worker Pool Registry** | `POST /api/workers/register`: Idempotent `ON CONFLICT (hostname) DO UPDATE` worker registration |
| **Cluster Overview & Logs** | `GET /api/overview` + Next.js dashboard with KPI cards, runs table, worker status, and interactive log viewer |
| **Prometheus Exporter** | `GET /metrics`: Exposition format `0.0.4` counters and gauges |

---

## Application Screenshots

Captured from the live Go + PostgreSQL 16 + Next.js 15 application during Playwright E2E verification.

### Desktop Dashboard & Run Logs
![SimulationGrid Desktop Dashboard](docs/assets/screenshots/dashboard.png)

### Responsive Mobile Layout (`375x812`)
![SimulationGrid Mobile Dashboard](docs/assets/screenshots/mobile-dashboard.png)

| Screenshot | Demonstrated State | E2E Verification |
|---|---|---|
| `dashboard.png` | Cluster KPIs, experiment submission form, scheduled runs table, worker pool, and selected run logs | Experiment creation + job scheduling |
| `mobile-dashboard.png` | Responsive stacked form, KPIs, and runs table with zero horizontal overflow at `375x812` | Mobile viewport overflow assertion |

---

## Technology Stack

- **Backend**: Go 1.23 (`net/http`, `database/sql`, `github.com/lib/pq`)
- **Frontend**: Next.js 15, React 19, TypeScript
- **Database & Infra**: PostgreSQL 16, Redis 7 (provisioned in Compose), Kubernetes Deployment (`k8s/deployment.yaml`)
- **Testing**: `go test`, `go vet`, Playwright

---

## System Architecture

```mermaid
flowchart LR
    UI["Next.js 15 + React 19 UI<br/>(page.tsx, RunForm.tsx)"]
    API["Go HTTP Server (:14905)<br/>main.go · overview.go · handlers.go"]
    DB[("PostgreSQL 16<br/>workers · experiments · simulation_jobs")]
    PROM["Prometheus Scraper<br/>GET /metrics"]

    UI -->|REST JSON| API
    API -->|Transactional SQL| DB
    PROM -->|Scrape 0.0.4| API
```

---

## Major Workflows

1. **Startup & Seeding**: Go API retries PostgreSQL connection (`10` attempts), runs `initSchema`, and seeds 3 workers (`sim-node-eu-01`, `sim-node-us-02`, `sim-node-ap-03`), 2 experiments, and 2 completed jobs.
2. **Submit & Schedule**: Submitting the form creates an experiment (`POST /api/experiments`), immediately schedules a job (`POST /api/jobs/schedule`), selects the least-loaded eligible worker, and refreshes the runs table and log inspector.
3. **Inspect Logs & Metrics**: Clicking any row in `Simulation Runs & Artifacts` displays its execution log; `/metrics` reports live job and worker counts.

---

## Database & Data Model

| Table | Purpose | Key Columns |
|---|---|---|
| `workers` | Compute node registry | `id` (PK), `hostname` (unique), `region`, `cpu_cores`, `max_slots`, `active_slots`, `status` |
| `experiments` | Solver definitions | `id` (PK), `name`, `solver`, `cpu_limit`, `mem_mb`, `iterations`, `created_at` |
| `simulation_jobs` | Scheduled run records | `id` (PK), `experiment_id` (FK CASCADE), `worker_id` (FK CASCADE), `seed`, `status`, `duration_ms`, `convergence_error`, `artifact_uri`, `logs` |

---

## API Overview

| Method & Path | Description |
|---|---|
| `GET /api/health` | DB ping check (`200` / `503`) |
| `GET /api/overview` | Workers, experiments, up to 50 recent jobs, and summary KPIs |
| `POST /api/experiments` | Create experiment (`201` / `400` / `422`) |
| `POST /api/jobs/schedule` | Schedule job onto eligible worker (`201` / `400` / `404` / `409`) |
| `POST /api/workers/register` | Upsert compute worker (`201` / `400`) |
| `GET /metrics` | Prometheus text exposition metrics |

---

## Directory Structure

```text
simulationgrid/
├── backend/
│   ├── db.go               # Schema bootstrap, seeders, deterministic solver metrics
│   ├── handlers.go         # Experiment, job scheduling (tx), worker registration
│   ├── main.go             # Entrypoint, DB retry loop, CORS, /metrics
│   ├── main_test.go        # Unit & PostgreSQL API integration tests
│   ├── models.go           # Domain structs
│   ├── overview.go         # /api/health and /api/overview handlers
│   └── go.mod
├── frontend/
│   ├── e2e/simulationgrid.spec.ts
│   └── src/app/
│       ├── components/RunForm.tsx
│       ├── layout.tsx
│       ├── page.tsx
│       └── types.ts
├── docs/
├── k8s/deployment.yaml
├── docker-compose.yml
└── docker-compose.host.yml
```

---

## Local Setup & Running

1. **Start PostgreSQL**:
   ```bash
   cp .env.example .env
   docker compose -f docker-compose.yml -f docker-compose.host.yml up -d
   ```
2. **Start Go API (`http://127.0.0.1:14905`)**:
   ```bash
   cd backend && go run .
   ```
3. **Build & Start Next.js UI (`http://127.0.0.1:13905`)**:
   ```bash
   cd frontend && npm install && npm run build && npm run start -- -p 13905 -H 127.0.0.1
   ```

---

## Automated Testing & Verification

```bash
cd backend && go vet ./... && go test -v ./...
cd frontend && npm run build && npx playwright test
```

| Suite | Result | Scope |
|---|---|---|
| Go Vet & Test | **2/2 passed** | Solver metric scaling, `422` unsupported solver, `404` missing experiment, job scheduling, `/metrics` |
| Next.js Build | **Passed** | `next build` TypeScript + ESLint + static bundle |
| Playwright E2E | **1/1 passed** | Experiment submission, job completion banner, table persistence, mobile `375x812` overflow check |

---

## Deployment

- **Kubernetes**: `k8s/deployment.yaml` defines a 2-replica `simulationgrid-api` deployment on port `14905` with CPU/memory limits.
- **Docker Compose**: `docker-compose.yml` provisions `postgres:16-alpine` (`16305`) and `redis:7-alpine` (`16405`).

---

## Known Limitations & Roadmap

- **Known Limitations**:
  - Solver execution uses a deterministic performance/convergence model rather than dispatching to external HPC/Redis worker daemons (Redis is provisioned in Compose but not yet wired).
  - Wildcard CORS (`*`) and open endpoints without authentication or rate limiting.
- **Roadmap**:
  - Wire Redis job queue for async worker execution, add JWT/API-key auth, restrict CORS, and add a worker registration UI.

---

## Documentation Index

- [PROJECT_STATUS.md](PROJECT_STATUS.md) · [TESTING.md](TESTING.md)
- [Audit Report](docs/AUDIT_REPORT.md) · [Feature Verification Matrix](docs/FEATURE_VERIFICATION_MATRIX.md) · [Defect Register](docs/DEFECT_REGISTER.md)
- [E2E Test Report](docs/E2E_TEST_REPORT.md) · [Security Audit](docs/SECURITY_AUDIT.md) · [Final Quality Report](docs/FINAL_QUALITY_REPORT.md)

## License

Copyright 2026 Jimit Chavda. Licensed under the [Apache License, Version 2.0](LICENSE).
