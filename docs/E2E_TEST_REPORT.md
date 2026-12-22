# End-to-End Test Report — SimulationGrid (R05)

- **Environment**: PostgreSQL 16 (`127.0.0.1:16305`), Go API (`127.0.0.1:14905`), Next.js 15 (`127.0.0.1:13905`), Chromium headless.
- **Playwright E2E (`frontend/e2e/simulationgrid.spec.ts`)**: **1/1 PASSED** (verified experiment creation, job scheduling, status message, table update, and `375x812` mobile viewport zero horizontal overflow).
- **Evidence**: `test-results/01-desktop.png`, `test-results/02-mobile.png`.
