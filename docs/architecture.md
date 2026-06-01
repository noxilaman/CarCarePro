# Architecture

## Phase 0 Scope

This repository is a monorepo with a modular monolith backend and a PWA-ready frontend shell. Phase 0 only establishes the development environment, runtime wiring, and project boundaries.

## Phase 1 Scope

Phase 1 starts the domain foundation using the glossary in `CONTEXT.md`. It may add reviewed database schema and documentation, but should not add full business workflows before API contracts are agreed.

## Applications

- `apps/api`: Go API using Gin, GORM, MySQL, Redis, and Asynq client setup.
- `apps/web`: Next.js App Router frontend using TypeScript and Tailwind CSS.

## Backend Shape

The backend is organized around internal packages and future modules. Route groups exist for the major business areas, but no business behavior is implemented yet.

The API exposes:

- `GET /health`
- `/api/v1/*` placeholder module routes

The database schema foundation is documented in `docs/data-model.md`.

Auth and permission direction is documented in `docs/auth-permission.md`.

Phase 1 API contracts are documented in `docs/api-contracts.md`.

Backend implementation rules are documented in `docs/backend-implementation-spec.md`.

## Infrastructure

Docker Compose runs:

- MySQL 8
- Redis 7
- Go API
- Next.js web app

## Future Integrations

- Queue workers through Asynq
- WebSocket realtime updates
- Object storage through S3 or Cloudflare R2
