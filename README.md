# FinGuard

A robust, production-ready REST API for finance data processing and access control.

## Architecture Overview

FinGuard is built with a clean package structure following production Go standards:
- **Separation of concerns**: Config, database, models, services, handlers, middleware, routes
- **Dependency injection**: Application struct holds all dependencies
- **Graceful shutdown**: Context-aware server lifecycle management
- **JWT authentication**: Stateless token-based auth with access/refresh tokens
- **Role-based access control**: Viewer, Analyst, Admin roles with middleware protection

## Tech Stack

- Language: Go
- Framework: Gin (with default logging & recovery middleware)
- Database: PostgreSQL
- ORM: GORM
- Authentication: JWT (access + refresh tokens)

## Project Structure

```
finguard/
├── app/
│   └── app.go              # Application dependency container
├── cmd/
│   └── finguard/
│       └── main.go         # Server bootstrap & graceful shutdown
├── pkg/
│   ├── config/             # Environment & config loading
│   ├── database/           # PostgreSQL GORM initialization
│   ├── models/             # User model with roles & GORM soft deletes
│   ├── services/           # AuthService business logic
│   ├── controllers/        # HTTP controller functions for auth endpoints
│   ├── middlewares/        # JWT auth & role-based authorization
│   ├── helpers/            # Password hashing & JWT token utilities
│   └── routes/             # Router setup & endpoint definitions
├── .env                    # Environment variables (DO NOT commit)
├── .gitignore
├── README.md
└── api_docs.yaml           # OpenAPI 3.0 specification
```

## Phase 1: Project Setup & JWT Authentication

**Goal**: Establish a secure foundation with user registration, login, and role-based access control.

### Deliverables

#### 1. Configuration & Database
- ✓ Load secrets from `.env` file with validation
- ✓ PostgreSQL connection pooling via GORM
- ✓ User model with UUID primary key, email uniqueness, soft deletes

#### 2. User Model
- ✓ Fields: ID (UUID), Name, Email, PasswordHash, Role, Status
- ✓ Role constants: `viewer`, `analyst`, `admin`
- ✓ Status constants: `active`, `inactive`
- ✓ Timestamps: CreatedAt, UpdatedAt, DeletedAt (soft delete)

#### 3. Authentication
- ✓ Password hashing using bcrypt (cost=12)
- ✓ JWT token generation (access: 10 min, refresh: 7 days)
- ✓ JWT validation with claims extraction
- ✓ Global JWT secret loaded from environment

#### 4. Authorization
- ✓ JWT parser middleware with Bearer token extraction
- ✓ Role-based access control middleware (struct-based, no maps)
- ✓ Context injection of authenticated user ID and role

#### 5. API Endpoints (Public)
- `POST /api/v1/register` - User registration (defaults to `viewer` role)
- `POST /api/v1/login` - Authentication returning access + refresh tokens

#### 6. API Endpoints (Protected)
- `POST /api/v1/admin/register` - Admin-only user creation (requires `admin` role)

#### 7. Server
- ✓ Graceful shutdown (20s timeout for in-flight requests)
- ✓ Signal handling (SIGINT, SIGTERM)
- ✓ Clean logging at startup and shutdown
- ✓ HTTP timeouts configured (Read: 10m, Write: 10m, Idle: 60m)

### Response Format

#### Login Success (200 OK)
```json
{
  "message": "login successful",
  "data": {
    "access_token": "eyJhbGc...",
    "refresh_token": "eyJhbGc...",
    "user": {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "name": "John Doe",
      "email": "john@example.com",
      "role": "viewer",
      "status": "active",
      "created_at": "2026-04-03T10:00:00Z",
      "updated_at": "2026-04-03T10:00:00Z"
    }
  }
}
```

#### Error Handling
- `400 Bad Request` - Invalid payload or validation
- `401 Unauthorized` - Invalid credentials
- `403 Forbidden` - Insufficient permissions or inactive user
- `409 Conflict` - Email already registered
- `500 Internal Server Error` - Server error

## Quick Start

### Prerequisites
- Go 1.25+
- PostgreSQL 13+
- `migrate` CLI (optional, for migrations)

### Setup

1. Clone the repository
   ```bash
   git clone <repo>
   cd finguard
   ```

2. Create `.env` file (copy from template)
   ```bash
   cp .env.example .env
   ```

3. Update `.env` with your PostgreSQL credentials
   ```
   DB_HOST=localhost
   DB_PORT=5432
   DB_USER=postgres
   DB_PASSWORD=your_password
   DB_NAME=finguard
   JWT_SECRET=your_secret_key_at_least_32_chars_long
   PORT=8080
   GIN_MODE=debug
   ```

4. Install dependencies
   ```bash
   go mod tidy
   ```

5. Run the server
   ```bash
   go run ./cmd/finguard
   ```

Server will start on `http://localhost:8080`

### Testing

#### Register a user
```bash
curl -X POST http://localhost:8080/api/v1/register \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Doe",
    "email": "john@example.com",
    "password": "SecurePassword123"
  }'
```

#### Login
```bash
curl -X POST http://localhost:8080/api/v1/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "john@example.com",
    "password": "SecurePassword123"
  }'
```

#### Access protected endpoint (with token)
```bash
curl -X POST http://localhost:8080/api/v1/admin/register \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <access_token_from_login>" \
  -d '{
    "name": "Admin User",
    "email": "admin@example.com",
    "password": "AdminPassword123",
    "role": "admin"
  }'
```

## Next Phases

- **Phase 2**: Financial Records Management
- **Phase 3**: Rate Limiting & Audit Logging
- **Phase 4**: Advanced Reporting & Analytics

---

**Built with production standards in mind. Follow the 12-factor app principles.**
