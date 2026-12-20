# Testing — SimulationGrid

## Backend (`go test`)
- `backend/main_test.go`:
  - `TestComputeSimulationMetrics`: PASS
  - `TestSimulationGridAPIScheduleAndMetrics`: PASS
- Result: **2 passed** against live PostgreSQL (`127.0.0.1:16305`).

## End-to-End (Playwright)
- `frontend/e2e/simulationgrid.spec.ts`:
  - `SimulationGrid schedules experiment and renders run result` against live Go API (`14905`) + Next.js (`13905`).
