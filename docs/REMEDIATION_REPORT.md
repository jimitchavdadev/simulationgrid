# Remediation Report — SimulationGrid (R05)

1. Modularized Go backend (`models.go`, `db.go`, `overview.go`, `handlers.go`, `main.go`) and Next.js frontend (`types.ts`, `components/RunForm.tsx`, `page.tsx`) so all files are `<= 150` lines.
2. Added transactional `FOR UPDATE` worker selection, `allowedSolvers` (`422`), HTTP method guards (`405`), `db.Ping()` error capture, and `API_HOST` env support.
3. Added UI error alerts, `<label>` elements, and responsive mobile CSS.
4. Expanded `main_test.go` (422 & 404 cases) and `simulationgrid.spec.ts` (mobile viewport check).
