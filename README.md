# Multi-Branch Automotive Service SaaS

Environment and domain foundation scaffold for an API-first, PWA-ready automotive service SaaS.

## Prerequisites

- Docker and Docker Compose
- Go 1.22+
- Node.js 20+
- npm 10+
- `golang-migrate` CLI for local migration commands

## Start With Docker

```bash
cp .env.example .env
make up
```

Services:

- Web: http://localhost:3000
- API: http://localhost:8080
- MySQL: localhost:3306
- Redis: localhost:6379

## Run Backend Locally

Start MySQL and Redis with Docker, then run the API:

```bash
cp .env.example .env
docker compose up mysql redis
make api
```

The backend reads configuration from `.env`, connects to MySQL and Redis, initializes GORM, and exposes `/health` plus versioned API placeholders under `/api/v1`.

## Run Frontend Locally

```bash
cd apps/web
npm install
npm run dev
```

Set `NEXT_PUBLIC_API_URL=http://localhost:8080` when running outside Docker.

## Check Health

```bash
curl http://localhost:8080/health
```

Expected response:

```json
{
  "status": "ok",
  "mysql": "ok",
  "redis": "ok"
}
```

The frontend health page is available at http://localhost:3000/health.

## Phase 1 API Development

Company and Branch reference CRUD modules have started. Until JWT auth is implemented, local protected routes use temporary development headers:

```bash
curl http://localhost:8080/api/v1/branches \
  -H "X-Company-ID: <company-id>" \
  -H "X-Role: company_owner" \
  -H "X-All-Branches: true"
```

Run `go mod tidy` after Go is installed to refresh `go.sum`.

Seeded API checks:

```bash
curl http://localhost:8080/api/v1/companies/me \
  -H "X-Company-ID: 00000000-0000-4000-8000-000000000001" \
  -H "X-User-ID: 00000000-0000-4000-8000-000000001001" \
  -H "X-Role: company_owner" \
  -H "X-All-Branches: true"

curl http://localhost:8080/api/v1/branches \
  -H "X-Company-ID: 00000000-0000-4000-8000-000000000001" \
  -H "X-User-ID: 00000000-0000-4000-8000-000000001001" \
  -H "X-Role: company_owner" \
  -H "X-All-Branches: true"
```

## Migrations

Install `golang-migrate`, start MySQL, then run:

```bash
make migrate-up
make migrate-down
```

Phase 0 includes an initial migration stub. Phase 1 starts the core domain foundation migration.

## Seed Data

Development seed data creates one Company, one Branch, one Company Owner, and the owner's branch permission:

```bash
make seed
```

Seed IDs:

- Company: `00000000-0000-4000-8000-000000000001`
- Branch: `00000000-0000-4000-8000-000000000101`
- Owner: `00000000-0000-4000-8000-000000001001`

## Tests

Backend unit tests:

```bash
cd apps/api
go test ./...
```

## Project Structure

```text
apps/
  api/     Go, Gin, GORM API
  web/     Next.js, React, TypeScript, Tailwind frontend
packages/
  shared/  Shared package placeholder
infra/
  docker/  Dockerfiles
  mysql/   MySQL infrastructure
  redis/   Redis infrastructure
  vps/     No-Docker VPS deployment templates
docs/      Architecture and setup notes
```

## Docs

- `PRODUCT.md`: product design context for Impeccable
- `DESIGN.md`: frontend visual system for Impeccable
- `docs/architecture.md`: system shape and boundaries
- `docs/setup.md`: local development setup
- `docs/standard.md`: project standards
- `docs/deploy.md`: deployment notes
- `docs/vps-no-docker-deploy.md`: VPS deployment without Docker
- `docs/data-model.md`: Phase 1 data model foundation
- `docs/auth-permission.md`: Phase 1 auth and permission design
- `docs/api-contracts.md`: Phase 1 API contract draft
- `docs/backend-implementation-spec.md`: backend module implementation rules
- `docs/adr/`: architecture decision records
- `progress.md`: current project progress
- `progress/all.md`: full progress log
- `progress/phase0.md`: Phase 0 progress
- `progress/phase1.md`: Phase 1 progress

## Next Phase Plan

1. Define tenancy, company, branch, and user domain boundaries.
2. Add authentication and authorization design.
3. Validate the Phase 1 core domain migration.
4. Add API contract documentation.
5. Add CI checks for linting, tests, builds, and migrations.
