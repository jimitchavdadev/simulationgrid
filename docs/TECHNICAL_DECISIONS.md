# Technical Decisions — SimulationGrid: Distributed Simulation Platform (R05)

**Verification Status:** `IMPLEMENTED AND VERIFIED`

## Recorded Architectural & Implementation Decisions
- Selected 12. Research & Scientific Computing stack (Verified: Go+Postgres+Redis+Prometheus+Next.js 15, go test 2/2, Playwright 1/1, <1GB) for clean separation of concerns, reproducible local container setup, and automated verification.
- Local Docker networking uses `docker-compose.host.yml` alongside `docker-compose.yml` on hosts where bridge `veth` creation is restricted.
