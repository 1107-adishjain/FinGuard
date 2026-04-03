# FinGuard

FinGuard is a production-grade REST API for Finance Data Processing and Access Control. It demonstrates backend architecture, secure authentication, role-based authorization, financial record lifecycle management, and summary analytics APIs for dashboard use cases.

## Objective Alignment

This implementation is designed to satisfy the technical assessment goals:
- Clear backend architecture and separation of concerns
- Correct data modeling and persistence
- Business logic in services, not controllers
- Strict backend-level access control
- Validation and reliable error handling
- Analytics and aggregation APIs beyond CRUD

## Tech Stack

- Language: Go
- Framework: Gin
- Database: PostgreSQL
- ORM: GORM
- Authentication: JWT (access token + refresh token cookie)
- Precision Library: github.com/shopspring/decimal

## Project Structure

```text
finguard/
  cmd/finguard/main.go
  pkg/
    config/
    database/
    models/
    helpers/
    services/
    controllers/
    middlewares/
    routes/
  app/app.go
  api_docs.yaml
  README.md
```

## API Architecture and Data Flow

### Request Lifecycle

1. Request enters Gin router in `pkg/routes/api.go`.
2. Protected routes pass through:
   - IP-based Rate Limiter middleware
   - JWT Auth middleware
   - Role middleware (RBAC policy)
3. Controller validates request payload and query inputs.
4. Controller calls service layer.
5. Service layer executes business rules and GORM queries.
6. Response is returned as JSON.

### Layered Responsibilities

- `models`: Database entities and enum-like constants (explicit strings, no iota)
- `services`: Domain logic, persistence operations, analytics queries
- `controllers`: HTTP mapping, validation, and response formatting
- `middlewares`: Auth, RBAC, and rate limiting
- `routes`: Endpoint registration and middleware composition

## Authentication and Access Control (RBAC)

### Roles

- `viewer`: dashboard summary read-only
- `analyst`: dashboard summary + financial records read/list/filter
- `admin`: full CRUD on financial records + admin-protected user registration

### RBAC Matrix

- `GET /api/v1/dashboard/summary`: viewer, analyst, admin
- `GET /api/v1/records`: analyst, admin
- `GET /api/v1/records/:id`: analyst, admin
- `POST /api/v1/records`: admin
- `PUT /api/v1/records/:id`: admin
- `DELETE /api/v1/records/:id`: admin

### Auth Design

- Access token returned in login response JSON.
- Refresh token stored as `HttpOnly` cookie (`refresh_token`).
- JWT claims include `user_id`, `email`, `role`.

## Financial Records Design

`FinancialRecord` includes:
- `id` (UUID)
- `user_id` (UUID FK)
- `amount` (decimal, precision-safe)
- `type` (`income` | `expense`)
- `category` (explicit constants such as `salary`, `food`, `rent`, `utilities`, etc.)
- `date`
- `notes`
- `created_at`, `updated_at`, `deleted_at` (soft delete)

Indexes are applied on `type`, `category`, and `date` for analytics query performance.

## Business Logic Coverage

### Financial Records

- Create
- Get by ID
- Update
- Soft Delete
- List with:
  - Pagination (`page`, `limit`)
  - Filtering (`startDate`, `endDate`, `type`, `category`)
  - Search (`query` on notes/category)

### Dashboard Summary APIs

Implemented using SQL/GORM aggregations (not in-memory loops):
- Total income
- Total expenses
- Net balance
- Category-wise totals
- Recent activity (latest 10)
- Monthly trends
- Weekly trends

## Validation and Error Handling

- Controllers validate incoming data and query params.
- Error responses use consistent structure:

```json
{
  "error": "brief description",
  "details": "specific reason"
}
```

Status codes used:
- `200` OK
- `201` Created
- `400` Bad Request
- `401` Unauthorized
- `403` Forbidden
- `404` Not Found
- `500` Internal Server Error

## Setup and Installation

### Prerequisites

- Go 1.25+
- PostgreSQL 13+

### Environment

Create `.env`:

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

Server starts on `http://localhost:8080`.

## Assumptions Made

1. Financial amounts are accepted as decimal strings and persisted using decimal-aware numeric columns.
2. Category set is explicit and controlled via constants for predictable analytics grouping.
3. Date inputs accept RFC3339 or `YYYY-MM-DD` for operational flexibility.
4. Analysts are allowed read access across records (not only own records) to support insight workflows.
5. Rate limiting is applied to protected API surface as abuse protection.

## Tradeoffs Considered

1. **Decimal vs Float**
   - Chosen: Decimal for monetary precision.
   - Tradeoff: Slightly more parsing overhead but avoids rounding drift.

2. **Soft Delete vs Hard Delete**
   - Chosen: Soft delete for auditability and safer recovery.
   - Tradeoff: Queries must account for deleted records, but GORM handles this by default.

3. **Relational PostgreSQL vs NoSQL**
   - Chosen: PostgreSQL for relational integrity, aggregations, and indexing.
   - Tradeoff: Schema evolution needs migrations, but domain consistency improves.

4. **Middleware RBAC vs Inline Controller Checks**
   - Chosen: Middleware for centralized policy enforcement.
   - Tradeoff: Adds route-level composition complexity but improves maintainability.

5. **Single service query layer vs repository abstraction**
   - Chosen: Service + GORM for faster delivery and clear logic ownership.
   - Tradeoff: Larger service files, but still maintainable with explicit boundaries.

## API Documentation

- OpenAPI Spec: `api_docs.yaml`
- Covers all auth, records, and dashboard endpoints with request/response schemas and security definitions.

## Current Completion Status

- Phase 1: Project setup + JWT auth + user model + base RBAC
- Phase 2: Financial record model + CRUD + filtering/pagination/search
- Phase 3: Dashboard summaries + trend analytics
- Phase 4: Access control hardening + rate limiting + documentation updates

FinGuard is structured to be clear, maintainable, and extensible for further enterprise features such as audit trails, policy engines, background jobs, and reporting exports.
