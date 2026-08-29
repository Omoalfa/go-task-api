# Task Manager API

A RESTful Task Manager backend API built with **Go** (Standard Library HTTP routing) and **PostgreSQL**. This project demonstrates clean modular architecture, JWT-based user authentication, password hashing with bcrypt, database migrations, and CRUD operations for personal tasks.

---

## Features

- **User Authentication**:
  - Registration with password hashing using `bcrypt`.
  - Login with JWT (JSON Web Token) generation.
  - JWT middleware for protecting private endpoints.
- **Task Management (CRUD)**:
  - Create, read, update, and delete tasks scoped to authenticated users.
- **Clean Architecture**:
  - Clear separation of concerns: Handlers (HTTP layer), Services (business logic), and Repositories (data access).
- **Graceful Shutdown**:
  - Handles `SIGINT` and `SIGTERM` signals for zero-downtime termination of database connections and HTTP server.
- **Database Migrations**:
  - Schema versioning with SQL migrations.

---

## Tech Stack

- **Language**: [Go](https://go.dev/) (Go 1.22+ / 1.25 standard library `net/http` routing)
- **Database**: [PostgreSQL](https://www.postgresql.org/)
- **Database Driver**: [`pgx/v5`](https://github.com/jackc/pgx) / `database/sql`
- **JWT**: [`golang-jwt/jwt/v5`](https://github.com/golang-jwt/jwt)
- **Password Hashing**: [`golang.org/x/crypto/bcrypt`](https://pkg.go.dev/golang.org/x/crypto/bcrypt)
- **Migrations**: [`golang-migrate`](https://github.com/golang-migrate/migrate)

---

## Project Structure

```text
task-manager/
├── cmd/
│   └── server/
│       └── main.go               # Application entrypoint & HTTP server setup
├── internal/
│   ├── config/
│   │   └── config.go             # Environment configuration loader
│   ├── database/
│   │   └── database.go           # PostgreSQL connection initialization
│   ├── modules/
│   │   ├── auth/                 # Authentication module (User model, Service, Handler, JWT, Middleware)
│   │   └── task/                 # Task module (Task model, Service, Handler, Repository)
│   └── response/
│       └── helper.go             # JSON response helper
├── migrations/                   # SQL migration files
├── scripts/                      # Quick start & migration execution scripts
├── go.mod
└── go.sum
```

---

## Getting Started

### Prerequisites

- [Go](https://go.dev/dl/) installed (version 1.22 or higher)
- [PostgreSQL](https://www.postgresql.org/) database running
- [golang-migrate CLI](https://github.com/golang-migrate/migrate/tree/master/cmd/migrate) (optional, for applying migrations)

---

### Environment Variables

The application requires the following environment variables:

| Variable | Description | Example / Default |
|---|---|---|
| `PORT` | Port number for the HTTP server | `8080` (default) |
| `DATABASE_URL` | PostgreSQL connection string (**Required**) | `postgres://user:password@localhost:5432/task?sslmode=disable` |
| `JWT_SECRET` | Secret key used to sign JWT tokens (**Required**) | `your_secret_key` |

---

### Database Setup & Migrations

1. Create your PostgreSQL database:
   ```bash
   createdb task
   ```

2. Run database migrations:
   ```bash
   migrate -source "file://migrations" -database "postgres://user:password@localhost:5432/task?sslmode=disable" up
   ```

To rollback migrations:
```bash
migrate -source "file://migrations" -database "postgres://user:password@localhost:5432/task?sslmode=disable" down
```

To create a new migration:
```bash
migrate create -dir migrations -ext sql <migration_name>
```

---

### Running the Application

Set the required environment variables and start the server:

```bash
PORT=8080 \
DATABASE_URL="postgres://user:password@localhost:5432/task?sslmode=disable" \
JWT_SECRET="supersecretkey" \
go run ./cmd/server
```

Or execute the helper script in `scripts/`:
```bash
./scripts/server_starter
```

---

## API Documentation

### Base URL
`http://localhost:8080/api`

---

### 1. Authentication Endpoints

#### Register User
- **Method**: `POST`
- **Path**: `/auth/register`
- **Request Body**:
  ```json
  {
    "email": "user@example.com",
    "password": "password123"
  }
  ```
- **Response** (`201 Created`):
  ```json
  {
    "id": 1,
    "email": "user@example.com",
    "created_at": "2026-08-29T10:00:00Z"
  }
  ```

#### Login User
- **Method**: `POST`
- **Path**: `/auth/login`
- **Request Body**:
  ```json
  {
    "email": "user@example.com",
    "password": "password123"
  }
  ```
- **Response** (`200 OK`):
  ```json
  {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
  }
  ```

---

### 2. Task Endpoints (Protected)

> **Note**: All task endpoints require the `Authorization` header:  
> `Authorization: Bearer <your_jwt_token>`

#### Create a Task
- **Method**: `POST`
- **Path**: `/tasks`
- **Request Body**:
  ```json
  {
    "title": "Complete Golang project"
  }
  ```
- **Response** (`201 Created`):
  ```json
  {
    "id": 1,
    "title": "Complete Golang project",
    "user_id": 1,
    "completed": false,
    "created_at": "2026-08-29T10:05:00Z"
  }
  ```

#### Get All Tasks
- **Method**: `GET`
- **Path**: `/tasks`
- **Response** (`200 OK`):
  ```json
  [
    {
      "id": 1,
      "title": "Complete Golang project",
      "user_id": 1,
      "completed": false,
      "created_at": "2026-08-29T10:05:00Z"
    }
  ]
  ```

#### Get Task by ID
- **Method**: `GET`
- **Path**: `/tasks/{id}`
- **Response** (`200 OK`):
  ```json
  {
    "id": 1,
    "title": "Complete Golang project",
    "user_id": 1,
    "completed": false,
    "created_at": "2026-08-29T10:05:00Z"
  }
  ```

#### Update Task
- **Method**: `PUT`
- **Path**: `/tasks/{id}`
- **Request Body**:
  ```json
  {
    "title": "Complete Golang project (updated)",
    "completed": true
  }
  ```
- **Response** (`200 OK`):
  ```json
  {
    "message": "Task updated successfully"
  }
  ```

#### Delete Task
- **Method**: `DELETE`
- **Path**: `/tasks/{id}`
- **Response** (`200 OK`):
  ```json
  {
    "message": "Task deleted successfully"
  }
  ```

---

## Testing with cURL

```bash
# 1. Register a new user
curl -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email": "test@example.com", "password": "password123"}'

# 2. Login to receive JWT token
TOKEN=$(curl -s -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email": "test@example.com", "password": "password123"}' | grep -o '"token":"[^"]*' | cut -d'"' -f4)

# 3. Create a new task
curl -X POST http://localhost:8080/api/tasks \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"title": "Learn Go routines"}'

# 4. Fetch all tasks
curl -X GET http://localhost:8080/api/tasks \
  -H "Authorization: Bearer $TOKEN"

# 5. Update task with ID 1
curl -X PUT http://localhost:8080/api/tasks/1 \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"title": "Learn Go routines and channels", "completed": true}'

# 6. Delete task with ID 1
curl -X DELETE http://localhost:8080/api/tasks/1 \
  -H "Authorization: Bearer $TOKEN"
```

