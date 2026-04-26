# URL Shortener

A high-performance, minimalist URL shortener service built with Go and PostgreSQL.

## Features

- **Base62 Encoding**: Generates short, URL-safe codes from auto-incrementing database IDs.
- **RESTful API**: Simple endpoints for shortening and redirecting.
- **Graceful Shutdown**: Handles OS signals to close connections cleanly.
- **Database Migrations**: Managed schema versioning.

## Prerequisites

- Go 1.22+
- PostgreSQL
- `golang-migrate` tool (optional, for migrations)

## Setup

1. **Environment Variables**: Create a `.env` file in the root directory (see `.env.example` if available).
   ```env
   APP_PORT=8000
   DB_HOST=localhost
   DB_PORT=5432
   DB_USER=postgres
   DB_PASSWORD=yourpassword
   DB_NAME=urldb
   DB_SSLMODE=disable
   ```

2. **Database Schema**: Apply the schema using `psql` or the migration tool.
   ```bash
   psql -h localhost -U postgres -d urldb -f schema.sql
   ```

3. **Install Dependencies**:
   ```bash
   go mod tidy
   ```

## Usage

### Run the Server
```bash
go run cmd/api/main.go
```

### API Endpoints

#### 1. Shorten a URL
- **Endpoint**: `POST /shorten`
- **Payload**: `{"url": "https://example.com"}`
- **Response**: `{"short_code": "1"}`

**Example**:
```bash
curl -X POST http://localhost:8000/shorten -H "Content-Type: application/json" -d '{"url": "https://google.com"}'
```

#### 2. Redirect
- **Endpoint**: `GET /{short_code}`
- **Response**: `302 Found` (Redirects to original URL)

**Example**:
```bash
curl -I http://localhost:8000/1
```

## Project Structure

- `cmd/api`: Entry point of the application.
- `internal/handler`: HTTP request handling and routing.
- `internal/service`: Business logic layer.
- `internal/repository`: Database interaction layer.
- `internal/base62`: ID-to-ShortCode encoding logic.
- `migrations`: SQL migration files.
