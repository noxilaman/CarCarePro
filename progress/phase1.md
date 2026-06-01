# Phase 1 Progress

## Status

Started.

## Goal

Create the initial domain foundation from the agreed glossary without implementing business workflows yet.

## Completed

- Backend unit test validation passed with `C:\Program Files\Go\bin\go.exe test ./...`.

## In Progress

- Core domain database migration validation.
- Auth and permission design review.
- API contract review.
- Backend implementation spec review.
- Company and Branch reference CRUD implementation.
- No-Docker VPS deployment architecture review.
- Frontend product design context initialized.
- Frontend visual system documented.

## Planned

- Review migration naming and relationships.
- Add minimal backend model structs if needed.
- Use API contracts to implement first CRUD endpoints.
- Expand Company and Branch tests after Go is available locally.
- Expand tests around health checks after database and Redis test doubles are introduced.
- Implement auth only after the design is reviewed.
- Prove manual VPS release flow before CI/CD automation.
- Generate DESIGN.md from the existing frontend when ready.

## Out Of Scope For Now

- Login implementation.
- CRUD modules beyond Company and Branch.
- Dashboard metrics.
- Queue jobs.
- WebSocket events.
- Storage integration.
