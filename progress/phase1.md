# Phase 1 Progress

## Status

Started.

## Goal

Create the initial domain foundation from the agreed glossary without implementing business workflows yet.

## Completed

- Backend unit test validation passed with `C:\Program Files\Go\bin\go.exe test ./...`.
- Frontend dependency audit cleaned to 0 vulnerabilities.
- Frontend lint passes with ESLint 9.
- Frontend production build passes on Next.js 16.2.6.
- Frontend product design context initialized.
- Frontend visual system documented.
- Dashboard frontend shell polished and locally verified.
- API runtime health validated with local MariaDB and Redis.
- Core domain migrations applied successfully to local MariaDB, schema version 2, dirty false.
- Development seed command validated.
- Seeded Company and Branch API endpoints validated with dev auth headers.
- HTTP handler unit tests added for Company and Branch endpoints.
- Backend unit test validation passed after handler test expansion with `C:\Program Files\Go\bin\go.exe test ./...`.
- Database-backed repository tests added for Company and Branch with transaction rollback fixtures.
- Backend unit test validation passed after repository test expansion with `C:\Program Files\Go\bin\go.exe test ./...`.
- Health check handler tests added for healthy, MySQL degraded, and Redis degraded responses.
- Backend unit test validation passed after health test expansion with `C:\Program Files\Go\bin\go.exe test ./...`.

## In Progress

- Auth and permission design review.
- API contract review.
- Backend implementation spec review.
- No-Docker VPS deployment architecture review.
- Company and Branch reference CRUD implementation.

## Planned

- Review migration naming and relationships.
- Add minimal backend model structs if needed.
- Use API contracts to implement first CRUD endpoints.
- Implement auth only after the design is reviewed.
- Prove manual VPS release flow before CI/CD automation.
- Install or vendor a repeatable migration runner for local and VPS workflows.

## Out Of Scope For Now

- Login implementation.
- CRUD modules beyond Company and Branch.
- Dashboard metrics.
- Queue jobs.
- WebSocket events.
- Storage integration.
