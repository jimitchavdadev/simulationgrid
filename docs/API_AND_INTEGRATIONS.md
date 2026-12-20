# API and Integrations — SimulationGrid: Distributed Simulation Platform (R05)

**Verification Status:** `IMPLEMENTED AND VERIFIED`

## 1. API Architecture
JSON-over-HTTP REST API serving the frontend application and automated test clients.

## 2. Detected Endpoints
- `HTTP /api/health`
- `HTTP /api/overview`
- `HTTP /api/experiments`
- `HTTP /api/jobs/schedule`
- `HTTP /api/workers/register`
- `HTTP /metrics`

## 3. Validation & Error Responses
- Malformed JSON or missing required parameters return `400 Bad Request` or `422 Unprocessable Entity`.
- Missing resources return `404 Not Found`.
