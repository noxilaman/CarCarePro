# API Contracts

## Phase 1 Scope

These contracts define the first CRUD surface before implementation. They should guide backend handlers, frontend API clients, and tests.

Phase 1 contracts cover:

- Companies
- Branches
- Users
- Customers
- Vehicles
- Catalog Services

Auth implementation is still pending, but protected route expectations are included.

## API Conventions

Base path:

```text
/api/v1
```

Response envelope for single resources:

```json
{
  "data": {}
}
```

Response envelope for lists:

```json
{
  "data": [],
  "pagination": {
    "page": 1,
    "page_size": 20,
    "total": 0
  }
}
```

Error response:

```json
{
  "error": {
    "code": "validation_error",
    "message": "Validation failed",
    "details": {}
  }
}
```

Common query parameters:

- `page`: default `1`
- `page_size`: default `20`, max `100`
- `q`: optional search query
- `branch_id`: optional branch filter when allowed

Common status codes:

- `200 OK`: read or update success
- `201 Created`: create success
- `204 No Content`: delete success
- `400 Bad Request`: invalid request shape
- `401 Unauthorized`: missing or invalid auth
- `403 Forbidden`: role or branch scope denied
- `404 Not Found`: resource not found or not visible to User
- `422 Unprocessable Entity`: validation error
- `500 Internal Server Error`: unexpected server error

## Auth Expectations

All endpoints below require authentication once auth is implemented.

Every request is scoped by the authenticated User's `company_id`. Clients should not send `company_id` in normal create/update payloads unless explicitly documented.

Branch-scoped endpoints must check whether the User can access the target `branch_id`.

During early backend implementation, local development may use temporary headers such as `X-Company-ID`, `X-Role`, and `X-Branch-IDs` until JWT auth is implemented.

## Companies

### GET /api/v1/companies/me

Returns the current User's Company.

Allowed roles:

- Company Owner
- Branch Manager
- Service Advisor
- Technician

Response:

```json
{
  "data": {
    "id": "company_123",
    "name": "Car Care Pro",
    "legal_name": "Car Care Pro Co., Ltd.",
    "phone": "021234567",
    "email": "owner@example.com",
    "created_at": "2026-06-01T00:00:00Z",
    "updated_at": "2026-06-01T00:00:00Z"
  }
}
```

### PATCH /api/v1/companies/me

Updates the current User's Company.

Allowed roles:

- Company Owner

Request:

```json
{
  "name": "Car Care Pro",
  "legal_name": "Car Care Pro Co., Ltd.",
  "phone": "021234567",
  "email": "owner@example.com"
}
```

Response:

```json
{
  "data": {
    "id": "company_123",
    "name": "Car Care Pro",
    "legal_name": "Car Care Pro Co., Ltd.",
    "phone": "021234567",
    "email": "owner@example.com",
    "updated_at": "2026-06-01T00:00:00Z"
  }
}
```

## Branches

### GET /api/v1/branches

Lists Branches visible to the current User.

Allowed roles:

- Company Owner: all Branches
- Branch Manager: assigned Branches
- Service Advisor: assigned Branches
- Technician: assigned Branches

Response:

```json
{
  "data": [
    {
      "id": "branch_123",
      "name": "Rama 9",
      "code": "BKK-R9",
      "phone": "021234567",
      "address": "Bangkok",
      "created_at": "2026-06-01T00:00:00Z",
      "updated_at": "2026-06-01T00:00:00Z"
    }
  ],
  "pagination": {
    "page": 1,
    "page_size": 20,
    "total": 1
  }
}
```

### POST /api/v1/branches

Creates a Branch.

Allowed roles:

- Company Owner

Request:

```json
{
  "name": "Rama 9",
  "code": "BKK-R9",
  "phone": "021234567",
  "address": "Bangkok"
}
```

### PATCH /api/v1/branches/{branch_id}

Updates a Branch.

Allowed roles:

- Company Owner
- Branch Manager for the target Branch

Request:

```json
{
  "name": "Rama 9",
  "code": "BKK-R9",
  "phone": "021234567",
  "address": "Bangkok"
}
```

### DELETE /api/v1/branches/{branch_id}

Soft-deletes a Branch.

Allowed roles:

- Company Owner

Response:

```text
204 No Content
```

## Users

### GET /api/v1/users

Lists Users in the Company. Supports optional `branch_id` filter.

Allowed roles:

- Company Owner
- Branch Manager for assigned Branches

Response:

```json
{
  "data": [
    {
      "id": "user_123",
      "name": "Somchai",
      "email": "somchai@example.com",
      "phone": "0812345678",
      "role": "branch_manager",
      "is_active": true,
      "branch_ids": ["branch_123"],
      "created_at": "2026-06-01T00:00:00Z",
      "updated_at": "2026-06-01T00:00:00Z"
    }
  ],
  "pagination": {
    "page": 1,
    "page_size": 20,
    "total": 1
  }
}
```

### POST /api/v1/users

Creates a User.

Allowed roles:

- Company Owner

Request:

```json
{
  "name": "Somchai",
  "email": "somchai@example.com",
  "phone": "0812345678",
  "role": "branch_manager",
  "branch_ids": ["branch_123"],
  "temporary_password": "change-me"
}
```

Notes:

- Password handling may change when auth implementation is designed in detail.
- Creating or changing User permissions should create an Audit Event.

### PATCH /api/v1/users/{user_id}

Updates a User profile, role, active status, or Branch permissions.

Allowed roles:

- Company Owner

Request:

```json
{
  "name": "Somchai",
  "phone": "0812345678",
  "role": "branch_manager",
  "is_active": true,
  "branch_ids": ["branch_123"]
}
```

### DELETE /api/v1/users/{user_id}

Deactivates or soft-deletes a User.

Allowed roles:

- Company Owner

Response:

```text
204 No Content
```

## Customers

### GET /api/v1/customers

Lists Customers visible inside the User's Company. `branch_id` may filter by primary Branch or branch activity later.

Allowed roles:

- Company Owner
- Branch Manager
- Service Advisor

Response:

```json
{
  "data": [
    {
      "id": "customer_123",
      "primary_branch_id": "branch_123",
      "name": "Suda",
      "phone": "0812345678",
      "email": "suda@example.com",
      "customer_type": "individual",
      "created_at": "2026-06-01T00:00:00Z",
      "updated_at": "2026-06-01T00:00:00Z"
    }
  ],
  "pagination": {
    "page": 1,
    "page_size": 20,
    "total": 1
  }
}
```

### POST /api/v1/customers

Creates a Customer.

Allowed roles:

- Company Owner
- Branch Manager
- Service Advisor

Request:

```json
{
  "primary_branch_id": "branch_123",
  "name": "Suda",
  "phone": "0812345678",
  "email": "suda@example.com",
  "customer_type": "individual"
}
```

### GET /api/v1/customers/{customer_id}

Returns Customer details and summary vehicle count.

Allowed roles:

- Company Owner
- Branch Manager
- Service Advisor

### PATCH /api/v1/customers/{customer_id}

Updates Customer details.

Allowed roles:

- Company Owner
- Branch Manager
- Service Advisor

### DELETE /api/v1/customers/{customer_id}

Soft-deletes a Customer if no active Jobs block deletion.

Allowed roles:

- Company Owner
- Branch Manager

## Vehicles

### GET /api/v1/vehicles

Lists Vehicles visible inside the User's Company. Supports `customer_id`, `license_plate`, and `q` filters.

Allowed roles:

- Company Owner
- Branch Manager
- Service Advisor

### POST /api/v1/vehicles

Creates a Vehicle for a Customer.

Allowed roles:

- Company Owner
- Branch Manager
- Service Advisor

Request:

```json
{
  "customer_id": "customer_123",
  "license_plate": "ABC-1234",
  "province": "Bangkok",
  "brand": "Toyota",
  "model": "Camry",
  "color": "White",
  "year": 2022,
  "vin": "VIN123"
}
```

### GET /api/v1/vehicles/{vehicle_id}

Returns Vehicle details.

Allowed roles:

- Company Owner
- Branch Manager
- Service Advisor

### PATCH /api/v1/vehicles/{vehicle_id}

Updates Vehicle details.

Allowed roles:

- Company Owner
- Branch Manager
- Service Advisor

### DELETE /api/v1/vehicles/{vehicle_id}

Soft-deletes a Vehicle if no active Jobs block deletion.

Allowed roles:

- Company Owner
- Branch Manager

## Catalog Services

### GET /api/v1/services

Lists Catalog Services. Supports optional `branch_id` filter.

Allowed roles:

- Company Owner
- Branch Manager
- Service Advisor

Response:

```json
{
  "data": [
    {
      "id": "service_123",
      "branch_id": null,
      "name": "Premium Wash",
      "code": "WASH-PREMIUM",
      "description": "Premium exterior and interior wash",
      "base_price": 1200,
      "is_active": true,
      "created_at": "2026-06-01T00:00:00Z",
      "updated_at": "2026-06-01T00:00:00Z"
    }
  ],
  "pagination": {
    "page": 1,
    "page_size": 20,
    "total": 1
  }
}
```

### POST /api/v1/services

Creates a Catalog Service.

Allowed roles:

- Company Owner
- Branch Manager

Request:

```json
{
  "branch_id": null,
  "name": "Premium Wash",
  "code": "WASH-PREMIUM",
  "description": "Premium exterior and interior wash",
  "base_price": 1200,
  "is_active": true
}
```

### PATCH /api/v1/services/{service_id}

Updates a Catalog Service.

Allowed roles:

- Company Owner
- Branch Manager for branch-specific services

### DELETE /api/v1/services/{service_id}

Soft-deletes or deactivates a Catalog Service.

Allowed roles:

- Company Owner
- Branch Manager for branch-specific services

## Open Contract Questions

- Should Customers and Vehicles be visible across all Branches by default?
- Should Customer deletion be blocked forever once service history exists?
- Should Catalog Services default to Company-wide or Branch-specific?
- Should User creation send invites instead of accepting temporary passwords?
