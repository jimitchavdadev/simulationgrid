# Codebase Guide — SimulationGrid: Distributed Simulation Platform (R05)

**Verification Status:** `IMPLEMENTED AND VERIFIED`

## 1. Directory & File Inventory
Total tracked source/config files (excluding `node_modules`, `.next`, `.git`, build caches): **23**

```text
.env
.env.example
.gitignore
CHANGELOG.md
PROJECT_STATUS.md
README.md
TESTING.md
docker-compose.host.yml
docker-compose.yml
backend/go.mod
backend/go.sum
backend/main.go
backend/main_test.go
frontend/next-env.d.ts
frontend/next.config.ts
frontend/package-lock.json
frontend/package.json
frontend/playwright.config.ts
frontend/tsconfig.json
frontend/e2e/simulationgrid.spec.ts
frontend/src/app/layout.tsx
frontend/src/app/page.tsx
k8s/deployment.yaml
```

## 2. Entry Points & Key Files
- **Frontend entry/pages:**
- `frontend/src/app/page.tsx`
- **Test suites:**
- `backend/main_test.go`
- `frontend/e2e/simulationgrid.spec.ts`

## 3. Dependency Management
- **Backend packages:** None listed
- **Frontend packages:** @playwright/test, @types/node, @types/react, @types/react-dom, next, react, react-dom, typescript
