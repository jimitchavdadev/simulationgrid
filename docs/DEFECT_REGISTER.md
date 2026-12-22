# Defect Register — SimulationGrid (R05)

| ID | Description | Severity | Affected Feature | Root Cause | Fix | Verification | Status |
|---|---|---|---|---|---|---|---|
| SIM-01 | `main.go` (449 lines) & `page.tsx` (209 lines) exceeded 200-line guideline | P1 — High | Maintainability | Monolithic files | Split Go backend into 5 files & Next.js into `page.tsx`, `RunForm.tsx`, `types.ts` (all <= 155 lines) | `wc -l` check | Resolved |
| SIM-02 | `handleScheduleJob` lacked transaction/`FOR UPDATE` lock | P1 — High | Job Scheduler | Unsynchronized `SELECT` + `INSERT` | Wrapped scheduling in `s.db.Begin()` with `FOR UPDATE` | `TestSimulationGridAPIScheduleAndMetrics` | Resolved |
| SIM-03 | `main.go` startup ignored `db.Ping()` error & hardcoded `127.0.0.1` bind | P2 — Medium | Reliability / Docker | `err` only checked `sql.Open`, not `db.Ping()` | Captured `pingErr` & added `API_HOST` env support | `main.go` inspection | Resolved |
| SIM-04 | `handleCreateExperiment` accepted arbitrary solver names; GET handlers accepted POST | P2 — Medium | API Validation | Missing solver allowlist & `r.Method` checks | Added `allowedSolvers` (`422`) and `405` method guards | `TestSimulationGridAPIScheduleAndMetrics` | Resolved |
| SIM-05 | UI lacked `refresh()` error handling, `<label>`s, and mobile responsive grid | P2 — Medium | Frontend UX | Missing `try/catch` and media queries | Added `errorMsg` alert, `<label>`, responsive `@media` CSS | `simulationgrid.spec.ts` | Resolved |
