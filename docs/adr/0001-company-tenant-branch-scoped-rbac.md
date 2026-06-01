# ADR 0001: Company Tenant With Branch-Scoped RBAC

## Status

Accepted

## Context

The product supports automotive service businesses that may operate multiple Branches. Users need different operational access depending on their role and assigned Branches.

The glossary defines Company as the tenant boundary and Branch as an operating location inside a Company.

## Decision

Use Company as the tenant boundary and apply branch-scoped role-based access control for operational records.

Every User belongs to one Company. Users may receive access to all Branches or selected Branches depending on their role and assignment.

## Consequences

- Company Owner can manage and report across all Branches.
- Branch-level Users can be limited to assigned Branches.
- Most operational tables need `company_id`, and branch-scoped tables also need `branch_id`.
- API authorization must check both role and Branch scope.
- Dashboard behavior can naturally show all-company or branch-limited views.

## Alternatives Considered

- Branch as tenant: rejected because it would make multi-branch reporting and shared Customers/Vehicles harder.
- Role-only access: rejected because it cannot safely limit Users to specific Branches.
- Fully custom permissions in Phase 1: deferred because it adds complexity before core workflows are implemented.
