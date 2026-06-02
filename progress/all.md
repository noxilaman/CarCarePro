# All Progress

## Current Phase

Phase 1: Domain foundation.

## Phase 0 Completed

- Monorepo structure created.
- Go API scaffold created under `apps/api`.
- Next.js frontend scaffold created under `apps/web`.
- Docker Compose environment defined for MySQL, Redis, API, and Web.
- Backend config loading from `.env` added.
- Backend MySQL, Redis, GORM, and Asynq client setup added.
- Backend health endpoint added at `GET /health`.
- API v1 placeholder routes added.
- Migration folder and initial migration stub added.
- Frontend landing, health, and dashboard shell pages added.
- Architecture, setup, standard, and deploy docs added.
- Domain glossary started in `CONTEXT.md`.
- Domain terms aligned from `review` to `qc`.
- Domain terms aligned from `importexport` to `export`.

## Phase 1 Started

- Core domain migration added and validated against local MariaDB.
- Core domain data model documentation added.
- Backend unit tests added for config loading, request ID middleware, and placeholder routes.
- Auth and permission design added.
- ADR added for Company tenant with branch-scoped RBAC.
- Phase 1 API contract draft added for Companies, Branches, Users, Customers, Vehicles, and Catalog Services.
- Backend implementation spec added before CRUD implementation.
- Shared backend helpers implemented for API responses, app errors, pagination, and auth context.
- Company and Branch reference CRUD modules started.
- Temporary development auth context headers wired for early protected route testing.
- No-Docker VPS deployment architecture and templates added.
- Impeccable product context initialized with PRODUCT.md and live config.
- Impeccable design system documented with DESIGN.md and sidecar metadata.
- Dashboard frontend shell polished and verified with lint, build, and local route checks.
- Frontend dependency vulnerabilities resolved: upgraded Next/ESLint stack and overrode nested PostCSS to 8.5.10.
- Local MariaDB app user created and API `/health` validated with MySQL and Redis both ok.
- Phase 0 and Phase 1 migrations applied successfully to local MariaDB.
- Development seed command added and validated against local MariaDB.
- Seeded Company and Branch API endpoints validated against the running API.
- Phase 1 progress tracking added.
- Company and Branch HTTP handler unit tests added and validated.
- Company and Branch database-backed repository tests added and validated.
- Health check handler tests added and validated.

## Not Yet Done

- Authentication and authorization implementation.
- Queue workers.
- WebSocket realtime features.
- Object storage integration.
- CI/CD pipeline.
- Production deployment configuration.
- CRUD modules beyond Company and Branch.

## Known Local Environment Limits

- Docker was not available on PATH during local validation.
- Backend unit tests passed with `C:\Program Files\Go\bin\go.exe test ./...`.
- Go is installed, but the current shell PATH still does not resolve `go` directly.
- Frontend audit, lint, and production build pass.
- `migrate` CLI is not installed on PATH; migrations were validated with `go run` using golang-migrate.
