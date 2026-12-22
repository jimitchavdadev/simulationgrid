# Security Audit — SimulationGrid (R05)

- **SQL Injection**: Parameterized `$1..$7` PostgreSQL queries via `database/sql` + `lib/pq`.
- **Input Validation**: Solver allowlist (`422`), positive CPU/memory/iterations bounds (`400`), HTTP method enforcement (`405`).
- **Unresolved Risks**: `corsMiddleware` uses `Access-Control-Allow-Origin: *` and endpoints have no authentication/rate-limiting layer (single-tenant demo).
