# Data Model

## Phase 1 Foundation

Phase 1 starts the relational schema from the agreed glossary. It creates the core tables needed for tenancy, branch operations, customers, vehicles, service jobs, workflow tracking, QC, audit, and export.

## Tenant Boundary

`companies` is the top-level tenant table. Most operational tables include `company_id` so records can be scoped to the owning business.

## Branch Scope

`branches` belong to companies. Some records are branch-specific, while others can be company-wide and optionally linked to a branch.

## People

- `users`: login accounts for people working in the system.
- `user_branch_permissions`: branch access scope for users.
- `customers`: clients who receive automotive services.

## Vehicles And Service Work

- `vehicles`: customer vehicles.
- `bookings`: scheduled appointments.
- `jobs`: actual service work orders.
- `service_items`: service lines within a job.
- `catalog_services`: service offerings configured by the business.

## Operations

- `workflows`: ordered job processes.
- `workflow_steps`: stages inside a workflow.
- `work_zones`: operating stations inside a branch.
- `qc_checks`: internal checks before returning a vehicle.

## Evidence And Traceability

- `photos`: image evidence attached to service records.
- `audit_events`: important user or system actions.
- `export_jobs`: requested data exports.

## Current Limitations

- No auth flow is implemented yet.
- No CRUD API is implemented yet.
- No seed data is included.
- Status values are strings for early flexibility and should be formalized before production.
