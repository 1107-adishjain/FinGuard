# FinGuard

> Finance Data Processing and Access Control Backend

By Adish Jain

This project was built for backend assessment around API design, data modeling, business logic, access control, validation, and documentation quality.

---

## Project Snapshot

| Area | Summary |
| --- | --- |
| Backend Goal | Role-aware finance dashboard APIs with clean domain layering |
| Stack | Go, Gin, PostgreSQL, GORM, JWT |
| Core Capabilities | User management, records CRUD/filtering, dashboard analytics, RBAC |
| Quality Focus | Validation, consistent errors, maintainable structure, docs |

---

## 1. What This Project Solves

FinGuard models a finance dashboard backend where users with different roles interact with financial records and summary analytics.

It supports:

- user registration/login
- role-based permissions
- financial record CRUD
- filtered/paginated listing
- dashboard aggregation APIs
- consistent error handling
- PostgreSQL persistence with precision-safe monetary fields

---

## 2. Requirement Coverage Mapping

### Core Requirement 1: User and Role Management

- Implemented user model with role and status fields
- Roles: viewer, analyst, admin (explicit strings)
- Registration/login implemented
- Role-based restrictions enforced in middleware and route groups

### Core Requirement 2: Financial Records Management

FinancialRecord model implemented with:

- amount
- type (income/expense)
- category
- date
- notes

And APIs support:

- create/view/update/delete
- filtering by date range/type/category

### Core Requirement 3: Dashboard Summary APIs

Aggregation endpoints provide:

- total income
- total expenses
- net balance
- category-wise totals
- recent activity
- monthly and weekly trends

### Core Requirement 4: Access Control Logic

- Middleware-based RBAC implemented
- Viewer: dashboard summary only
- Analyst: dashboard + record read/list/filter
- Admin: full record CRUD + admin registration flow

### Core Requirement 5: Validation and Error Handling

- Request validation done at controller layer
- Domain validations in service layer
- Consistent error payload format:

```json
{
  "error": "brief description",
  "details": "specific reason"
}
```

- Status code discipline:
  - 200/201
  - 400
  - 401
  - 403
  - 404
  - 409
  - 500

### Core Requirement 6: Data Persistence

- PostgreSQL used for relational storage
- GORM used as ORM
- Soft delete support on financial records

### Optional Enhancements Implemented

- JWT auth with access token + refresh cookie
- Pagination and search
- Soft deletes
- Rate limiting middleware
- OpenAPI documentation

---

## 3. System Design and Architecture

### Layered Design

| Layer | Responsibility |
| --- | --- |
| routes | endpoint registration and middleware composition |
| middlewares | security headers, CORS, auth, RBAC, rate limiting |
| controllers | HTTP parsing, validation, response shaping |
| services | business rules + DB query orchestration |
| models | data entities and typed constants |
| helpers | shared utilities (password hashing and JWT generation) |

User management uses a dedicated controller to keep admin account-management endpoints separate from authentication handlers, preserving clear controller boundaries and consistent validation/error mapping.

### Request Flow (Protected Endpoint)

1. Request hits Gin router
2. Security headers middleware adds hardening response headers
3. CORS middleware handles preflight and headers
4. Rate limiter enforces per-IP traffic limits
5. Auth middleware validates JWT
6. Role middleware enforces endpoint permissions
7. Controller parses and validates input
8. Service applies business rules and queries DB
9. Controller returns standardized response

### Why this architecture

- Clear separation of concerns
- Testability and maintainability
- Centralized security controls
- Predictable request lifecycle

---

## 4. Data Flow and Query Strategy

### Record Listing

- Supports page/limit
- Applies optional filters with AND semantics
- Uses ILIKE search on notes/category
- Counts total first, then applies offset/limit ordering

### Dashboard Summary

- Uses SQL-level aggregation through GORM
- Avoids in-memory aggregation loops
- Trend grouping uses DATE_TRUNC for weekly/monthly windows

---

## 5. RBAC Matrix

| Endpoint | Allowed Roles |
| --- | --- |
| GET /api/v1/users | admin |
| PUT /api/v1/users/:id/status | admin |
| PUT /api/v1/users/:id/role | admin |
| GET /api/v1/dashboard/summary | viewer, analyst, admin |
| GET /api/v1/records | analyst, admin |
| GET /api/v1/records/:id | analyst, admin |
| POST /api/v1/records | admin |
| PUT /api/v1/records/:id | admin |
| DELETE /api/v1/records/:id | admin |
| POST /api/v1/admin/register | admin |

### 5.1 How to Fetch Total Income/Expense/Net/Category/Recent/Trends

Use a single endpoint:

- GET /api/v1/dashboard/summary

This endpoint returns all requested dashboard metrics together:

- total_income
- total_expenses
- net_balance
- category_totals
- recent_activity
- monthly_trends
- weekly_trends

Example:

```bash
curl -X GET http://localhost:8080/api/v1/dashboard/summary \\
  -H "Authorization: Bearer <access_token>"
```

Response shape:

```json
{
  "data": {
    "total_income": "10000.00",
    "total_expenses": "4500.00",
    "net_balance": "5500.00",
    "category_totals": [
      {
        "category": "salary",
        "income": "10000.00",
        "expense": "0.00",
        "net": "10000.00"
      }
    ],
    "recent_activity": [],
    "monthly_trends": [],
    "weekly_trends": []
  }
}
```

If you only need one metric (for example net balance), read that field from the same response payload.

---

## 6. Assumptions Made (Explicit)

1. Monetary values are transmitted as decimal strings.

- Reason: prevent floating-point rounding issues

2. Allowed categories are finite and fixed in this phase.

- salary
- food
- rent
- utilities
- transport
- healthcare
- entertainment
- investment
- other
- Reason: stable grouping for analytics and cleaner validation rules

3. Date input format accepts RFC3339 and YYYY-MM-DD.

- Reason: developer convenience for API clients while preserving consistent parsing

4. Admin can create records for any existing user_id.

- Reason: aligns with administrative management capability

5. Analyst can read all records, not only self-owned records.

- Reason: supports dashboard/insight use cases in assessment scenario

6. First admin bootstrap may require DB role promotion once.

- Reason: public registration flow blocks admin role creation unless creator is already admin

7. Timezone normalization is handled in UTC at response boundaries.

- Reason: avoid local timezone drift in dashboard trends and comparisons

---

## 7. Tradeoffs Considered

| Decision | Chosen | Tradeoff | Benefit |
| --- | --- | --- | --- |
| Decimal vs Float | decimal | manual string parsing overhead | exact monetary precision |
| Soft Delete vs Hard Delete | soft delete | hidden records remain in DB unless queried unscoped | recoverability and auditability |
| Middleware RBAC vs Inline checks | middleware-centric | route setup is more explicit/verbose | policy is centralized and consistent |
| PostgreSQL vs Document store | PostgreSQL | stricter schema management | strong constraints + efficient aggregations + reliable filtering |
| In-memory vs Shared rate limit | in-memory per-instance | not globally shared across multiple app instances | simple and fast for single-node assessment scope |

---

## 8. Error Handling Strategy

All failures return:

- error: short category message
- details: actionable context

Examples:

- invalid request payload
- validation failed
- authorization failed
- insufficient role permissions
- record not found

---

## 9. Setup and Run

### Prerequisites

- Go 1.25+
- PostgreSQL 13+

### Environment (.env)

```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=finguard
JWT_SECRET=replace_with_a_strong_secret_min_32_chars
PORT=8080
GIN_MODE=debug
```

### Run

```bash
go mod tidy
go run ./cmd/finguard
```

### Verify

- Health: GET http://localhost:8080/health
- OpenAPI spec: api_docs.yaml

---

## 10. Admin Bootstrap (Practical Note)

Because admin self-registration is intentionally restricted:

1. Register a normal user
2. Promote role to admin in DB once
3. Login as admin
4. Use /api/v1/admin/register for further role-managed user creation

---

## 11. API Documentation

OpenAPI specification in api_docs.yaml includes:

- endpoint contracts
- request/response schemas
- shared components
- security definitions
- role-protected route behavior
- validation and error response models

---

## 12. Current Scope Status

- Phase 1: setup + auth + user model + base RBAC
- Phase 2: financial records domain and CRUD/list features
- Phase 3: dashboard analytics endpoints
- Phase 4: access control hardening, rate limiting, user management APIs, and documentation quality

---

This implementation prioritizes clarity, correctness, and maintainability while keeping design choices explicit and documented.
