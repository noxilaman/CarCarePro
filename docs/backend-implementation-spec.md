# Backend Implementation Spec

## Purpose

This spec defines how backend CRUD modules should be implemented after the Phase 1 API contracts are reviewed.

It should be used with:

- `CONTEXT.md`
- `docs/data-model.md`
- `docs/auth-permission.md`
- `docs/api-contracts.md`

## Implementation Order

Recommended order:

1. Shared API response and error helpers.
2. Shared pagination helper.
3. Shared auth context placeholder.
4. Company module.
5. Branch module.
6. User module.
7. Customer module.
8. Vehicle module.
9. Catalog Service module.

Company and Branch should become the reference modules for later CRUD work.

## Module Structure

Each domain module should follow this shape:

```text
internal/modules/{module}/
  handler.go
  service.go
  repository.go
  model.go
  dto.go
  routes.go
  errors.go
  *_test.go
```

Use fewer files only when the module is genuinely tiny, but keep the same conceptual layers.

## Layer Responsibilities

### Handler

Responsible for:

- Binding route params, query params, and request JSON.
- Calling validation.
- Reading auth context.
- Calling service methods.
- Returning response envelopes.

Not responsible for:

- Business rules.
- Database queries.
- Permission decisions beyond passing context to services.

### Service

Responsible for:

- Use-case orchestration.
- Permission checks.
- Validation that requires database state.
- Transaction boundaries.
- Audit event decisions.

Not responsible for:

- HTTP request parsing.
- Raw SQL or GORM query details.

### Repository

Responsible for:

- GORM persistence.
- Query filters.
- Pagination queries.
- Soft delete queries.

Not responsible for:

- HTTP concerns.
- Role decisions.
- Request validation.

### Model

Responsible for:

- GORM table mapping.
- Database field tags.
- Timestamps and soft delete fields.

Models should not contain HTTP JSON tags unless they are also explicitly used as response DTOs. Prefer separate DTOs.

### DTO

Responsible for:

- Request structs.
- Response structs.
- Query structs.

DTOs own JSON names and validation tags.

## Shared Internal Packages

Add these shared packages before implementing CRUD:

```text
internal/apiresponse
internal/apperror
internal/pagination
internal/authctx
```

### apiresponse

Standard helpers:

- `Data(c, status, payload)`
- `List(c, status, items, pagination)`
- `NoContent(c)`
- `Error(c, err)`

### apperror

Standard error shape:

```json
{
  "error": {
    "code": "validation_error",
    "message": "Validation failed",
    "details": {}
  }
}
```

Recommended error codes:

- `bad_request`
- `validation_error`
- `unauthorized`
- `forbidden`
- `not_found`
- `conflict`
- `internal_error`

### pagination

Rules:

- Default `page`: `1`
- Default `page_size`: `20`
- Maximum `page_size`: `100`
- List responses must include `page`, `page_size`, and `total`.

### authctx

Temporary auth context until real auth middleware exists:

```go
type Role string

const (
  RoleCompanyOwner Role = "company_owner"
  RoleBranchManager Role = "branch_manager"
  RoleServiceAdvisor Role = "service_advisor"
  RoleTechnician Role = "technician"
  RoleAdmin Role = "admin"
)

type Actor struct {
  UserID string
  CompanyID string
  Role Role
  BranchIDs []string
  AllBranches bool
}
```

Handlers should read an `Actor` from context. During early implementation, tests may inject the Actor directly without implementing JWT yet.

The temporary development middleware reads:

- `X-User-ID`
- `X-Company-ID`
- `X-Role`
- `X-Branch-IDs`
- `X-All-Branches`

This is only a placeholder until JWT authentication is implemented.

## Validation Rules

Use `validator` tags on request DTOs.

Recommended patterns:

- Required string names: `required,min=1,max=255`
- Optional code fields: `omitempty,max=50`
- Optional phone fields: `omitempty,max=50`
- Optional email fields: `omitempty,email,max=255`
- IDs: `required`
- Money values: `omitempty,gte=0`
- Booleans should not be pointers unless partial update needs tri-state behavior.

Patch requests should use pointers for optional fields when the difference between omitted and empty matters.

## Permission Pattern

Services should call permission helpers before repository writes.

Recommended service flow:

1. Confirm Actor exists.
2. Confirm Actor belongs to the target Company.
3. Confirm Actor role allows the action.
4. Confirm Branch scope if a target Branch is involved.
5. Execute repository operation.
6. Write Audit Event if required.

Company Owner:

- Can access all Branches in the Company.

Branch Manager:

- Can manage assigned Branches.
- Can manage Customers, Vehicles, Jobs, QC, Work Zones, and Catalog Services within assigned Branch scope.

Service Advisor:

- Can manage intake-facing Customers, Vehicles, Bookings, Jobs, and Photos within assigned Branch scope.

Technician:

- Should not be granted general CRUD in Phase 1.

## Transactions

Use transactions when a use case writes more than one table.

Examples:

- Creating a User and branch permissions.
- Updating a User role and branch permissions.
- Creating a Job with Service Items.
- Creating an Audit Event as part of a sensitive update.

Single-table create/update/delete does not need a transaction unless it also writes audit events.

## ID Strategy

Use application-generated UUID strings for primary keys.

The database schema uses `CHAR(36)` IDs. The backend should generate IDs before insert so logs, audit events, and response payloads can reference the ID immediately.

## Time Strategy

Use UTC timestamps in API responses.

Database timestamps may use MySQL defaults, but service code should not depend on local timezone behavior.

## Soft Delete Strategy

Tables with `deleted_at` use soft delete.

Delete endpoints should:

- Return `204 No Content` on success.
- Return `404 Not Found` if the record does not exist or is outside scope.
- Return `409 Conflict` if deletion is blocked by active dependent records.

## Error Handling

Repository should return domain-readable errors where useful:

- not found
- conflict
- database failure

Service should translate repository errors into application errors.

Handler should use shared response helpers to return consistent JSON.

## Testing Pattern

Unit tests should cover:

- Request validation.
- Service permission decisions.
- Repository query behavior where practical.
- Handler response shape.

Preferred early pattern:

- Handler tests with mocked service interfaces.
- Service tests with mocked repositories.
- Repository tests later with a real test database or container.

Do not require MySQL or Redis for pure unit tests.

## First Reference Implementation

Implement Company and Branch first:

### Company

Endpoints:

- `GET /api/v1/companies/me`
- `PATCH /api/v1/companies/me`

Notes:

- Company is always resolved from Actor.CompanyID.
- Clients should not send `company_id`.
- Updating Company requires Company Owner.

### Branch

Endpoints:

- `GET /api/v1/branches`
- `POST /api/v1/branches`
- `PATCH /api/v1/branches/{branch_id}`
- `DELETE /api/v1/branches/{branch_id}`

Notes:

- Listing should respect Actor branch scope.
- Create and delete require Company Owner.
- Update allows Company Owner or Branch Manager for the target Branch.

## Out Of Scope

- Full auth implementation.
- JWT generation.
- Refresh tokens.
- CRUD modules beyond the agreed Phase 1 reference modules.
- Customer-facing review features.
- Import features.
- Queue workers.
- WebSocket realtime behavior.
- Object storage upload flow.
