# Feature Verification Matrix — SimulationGrid (R05)

| Feature | Requirement | UI | Backend | Database | Tests | Verification | Result | Evidence | Remediation |
|---|---|---|---|---|---|---|---|---|---|
| Cluster Overview & Metrics | List workers, experiments, jobs, summary, `/metrics` | `page.tsx` | `overview.go`, `main.go` | `workers`, `experiments`, `simulation_jobs` | `main_test.go` | `go test` + Playwright | Pass | `01-desktop.png` | Added method checks & `LIMIT 50` |
| Create Experiment | Validate solver/CPU/RAM/iterations & persist | `RunForm.tsx` | `handlers.go` | `experiments` | `main_test.go` | `go test` + Playwright | Pass | `2 passed` | Added `allowedSolvers` (`422`) |
| Schedule Job | Transactional eligible worker selection + metrics/logs | `page.tsx` | `handlers.go`, `db.go` | `simulation_jobs`, `workers` | `main_test.go`, `simulationgrid.spec.ts` | `go test` + Playwright | Pass | `1/1` E2E | Wrapped in `tx` with `FOR UPDATE` |
| Register Worker | Upsert compute worker by hostname | — | `handlers.go` | `workers` | — | Code inspection | Pass | `handlers.go` | Trimmed hostname |
| Error Handling & Mobile UI | Display API errors; 0 overflow at 375px | `page.tsx`, `RunForm.tsx` | — | — | `simulationgrid.spec.ts` | Playwright | Pass | `02-mobile.png` | Added `role="alert"`, `<label>`, responsive CSS |
