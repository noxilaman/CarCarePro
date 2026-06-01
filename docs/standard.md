# Project Standards

## Scope Discipline

Phase 0 is environment-only. Phase 1 may add reviewed domain schema foundations, but should still avoid business workflow implementation until API contracts are agreed.

## Documentation

- `README.md` explains how to use the project.
- `docs/setup.md` explains local setup.
- `docs/architecture.md` explains system shape and boundaries.
- `docs/deploy.md` explains deployment expectations.
- `docs/auth-permission.md` explains access-control direction.
- `docs/api-contracts.md` explains planned API request and response contracts.
- `docs/backend-implementation-spec.md` explains backend module implementation rules.
- `CONTEXT.md` is only a domain glossary.
- `progress.md` tracks current project progress.

## Backend

- Keep the backend as a modular monolith.
- Put application entrypoints under `apps/api/cmd`.
- Put internal packages under `apps/api/internal`.
- Keep module folders aligned with canonical domain terms in `CONTEXT.md`.
- Use `/api/v1` for versioned API routes.
- Keep `/health` outside versioned routes for infrastructure checks.
- Keep business tables aligned with `CONTEXT.md` and migration review.
- Keep authorization decisions aligned with `docs/auth-permission.md`.
- Keep route implementations aligned with `docs/api-contracts.md`.
- Keep backend module implementation aligned with `docs/backend-implementation-spec.md`.

## Frontend

- Use Next.js App Router.
- Keep UI simple and operational until real workflows are agreed.
- Read the API base URL from `NEXT_PUBLIC_API_URL`.
- Avoid adding UI flows before their backend domain is agreed.

## Database And Migrations

- Use migrations for schema changes.
- Do not edit applied migrations in later phases; add new migrations instead.
- Keep Phase 0 migrations limited to tooling validation.
- Use Phase 1 migrations for reviewed domain schema foundations.

## Environment

- `.env.example` is the source of expected configuration keys.
- `.env` is local-only and must not be committed.
- Docker service names should match internal connection defaults.

## Naming

- Use `Company` for the tenant business.
- Use `Branch` for operating locations.
- Use `Customer` for service customers.
- Use `Vehicle` for customer vehicles.
- Use `Job` for service work orders.
- Use `Booking` for scheduled appointments.
- Use `QC` for internal quality checks before vehicle handoff.
- Use `Export` for data extraction; Import is not in current scope.
