# Auth And Permission Design

## Phase 1 Scope

This document defines the access-control direction before implementing authentication, authorization middleware, or CRUD APIs.

Phase 1 should design the rules. Implementation comes after the API contracts are agreed.

## Identity Model

- A `User` is the login identity.
- Every User belongs to exactly one `Company`.
- A `Company` is the tenant boundary.
- A `Branch` is an operating location inside a Company.
- A User may access all Branches in the Company or only selected Branches.

## Recommended Roles

### Company Owner

Full access inside the Company.

Can manage:

- Company settings
- Branches
- Users
- Customers
- Vehicles
- Catalog Services
- Workflows
- Work Zones
- Bookings
- Jobs
- QC
- Exports
- Audit visibility

### Branch Manager

Operational manager for assigned Branches.

Can manage:

- Customers
- Vehicles
- Bookings
- Jobs
- Work Zones
- Technicians
- QC
- Branch-level dashboard

Cannot manage:

- Company-level settings
- Company Owner users
- Branches outside assigned scope

### Service Advisor

Front-desk or intake role for assigned Branches.

Can manage:

- Check-in
- Customers
- Vehicles
- Bookings
- Jobs
- Photos

Cannot manage:

- Users
- Security settings
- Company settings

### Technician

Service execution role for assigned Branches or Work Zones.

Can manage:

- Assigned Job visibility
- Assigned Service Item status
- Photos related to assigned work

Cannot manage:

- Customers
- Vehicles
- Billing-sensitive data
- User permissions

### Admin

Internal platform support role.

This role should be reserved for future platform operations and should not be mixed with normal Company users.

## Branch Scope Rules

Use branch scope in addition to role.

- Company Owner can access all Branches in the Company.
- Branch Manager can access assigned Branches.
- Service Advisor can access assigned Branches.
- Technician can access assigned Branches or assigned work.

Branch scope should be checked for records that carry `branch_id`, including:

- Booking
- Job
- Work Zone
- Photos linked to branch-scoped records
- Dashboard views

Records that are company-wide but may reference a Branch:

- Customer
- Vehicle
- Catalog Service
- Workflow

## Permission Check Shape

Every protected API should answer these questions:

1. Is the User authenticated?
2. Does the User belong to the target Company?
3. Does the User role allow the action?
4. If the record is branch-scoped, does the User have access to that Branch?
5. Should this action create an Audit Event?

## Token Direction

Use short-lived access tokens and server-side refresh token tracking later.

Recommended token claims:

- `sub`: User ID
- `company_id`: Company ID
- `role`: User role
- `branch_ids`: allowed Branch IDs or an `all_branches` flag
- `iat`
- `exp`

Do not put sensitive profile or permission details into client-readable tokens beyond what is required for API authorization.

## Audit Direction

Create Audit Events for:

- Login success or failure
- User creation or role change
- Branch permission change
- Job status change
- QC status change
- Customer or Vehicle merge/edit
- Export request and completion

## Initial Route Protection Plan

Public:

- `GET /health`

Auth required:

- All `/api/v1/*` routes after auth implementation starts

Role-sensitive:

- `/api/v1/users`
- `/api/v1/branches`
- `/api/v1/workflows`
- `/api/v1/exports`
- `/api/v1/dashboard`

Branch-sensitive:

- `/api/v1/bookings`
- `/api/v1/jobs`
- `/api/v1/qc`
- `/api/v1/customers`
- `/api/v1/vehicles`
- `/api/v1/services`

## Implementation Steps

1. Add password hashing and login endpoint.
2. Add JWT access token generation.
3. Add refresh token persistence.
4. Add authentication middleware.
5. Add role permission middleware.
6. Add branch scope checks.
7. Add audit events for security-sensitive actions.
8. Add unit tests for permission decisions.

## Open Questions

- Should Customers and Vehicles be visible across all Branches by default?
- Should Technician visibility be based only on assigned work or on full Branch access?
- Should Company Owner be allowed to perform Technician work directly?
