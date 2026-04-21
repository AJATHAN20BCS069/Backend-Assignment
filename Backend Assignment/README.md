# Rate-Limited API Service (Go/Gin)

A professional, production-considerate rate-limited API service built with Go and the Gin framework. It follows clean architecture principles and implements a thread-safe in-memory store for user statistics.

---

## Project Structure

```text
/cmd/main.go            # Entry point & dependency injection
/internal/handler       # Gin route handlers (HTTP layer)
/internal/service       # Business logic (Rate limiter logic)
/internal/store         # Data persistence (Thread-safe in-memory map)
/internal/model         # Data structures and models
```

---

## Getting Started

### Prerequisites
- Go 1.25+

### Installation

```bash
git clone <your-repo-url>
cd rate-limited-api-service
go mod tidy
```

### Running the Server

```bash
go run cmd/main.go
```

The server starts on **http://localhost:8080** by default.

---

## API Documentation

### `POST /request`

Processes a user request. Limit: **5 requests per user per minute**.

**Request Body:**
```json
{
  "user_id": "alice",
  "payload": "hello world"
}
```

**Success Response `200 OK`:**
```json
{
  "message": "Request processed successfully.",
  "user_id": "alice",
  "payload": "hello world"
}
```

**Rate Limit Exceeded `429 Too Many Requests`:**
```json
{
  "error": "Rate limit exceeded. Maximum 5 requests per minute.",
  "retry_after": 42,
  "reset_time": "Mon, 20 Apr 2026 15:50:00 GMT"
}
```

**Response Headers:**
| Header | Description |
|---|---|
| `Retry-After` | Standard header indicating seconds to wait (e.g., `42`) |
| `X-RateLimit-Limit` | Max requests allowed per window (5) |

---

## Bonus Features & Production Readiness

### 1. Retry Logic (Standard Compliance)
The service implements a standard compliance `Retry-After` header. When a `429` error is returned, the header tells the client exactly how many seconds to wait before the quota resets. This allows clients to implement "Exponential Backoff" correctly.

### 2. Queueing (Production Strategy)
While this version returns an immediate error for simplicity, a production version could handle bursts using:
- **Server-Side Queueing**: High-priority requests can be placed in a Redis-backed queue (Buffer) to be processed as soon as the quota allows, rather than rejecting them.
- **Traffic Shaping**: Using a "Leaky Bucket" algorithm to smooth out the flow of requests over time.

### `GET /stats`

Returns statistics for all users.

**Success Response `200 OK`:**
```json
{
  "users": [
    {
      "user_id": "alice",
      "request_count": 3,
      "reset_time": "2026-04-20T15:10:00.123Z"
    }
  ]
}
```

---

## Design Decisions

### Clean Architecture
The project is decoupled into layers:
- **Models**: Defines the state and data structures.
- **Store**: Handles thread-safe memory management.
- **Service**: Implements the rate-limiting business logic.
- **Handlers**: Bridges the HTTP layer with the service layer.

### Thread Safety
- Uses `sync.RWMutex` to ensure that concurrent read/write operations to the in-memory map do not cause race conditions. This is critical for production-ready services.
- `sync.RWMutex` is preferred over `sync.Mutex` for the store to allow multiple concurrent readers while ensuring exclusive access for writers.

---

## What I Would Improve With More Time

1. **Persistent Storage (Redis)**: For distributed systems, an in-memory store is local to one instance. Redis `INCR` + `EXPIRE` would be the industry standard for cross-instance rate limiting.
2. **Middleware Implementation**: Instead of checking the limit inside the handler/service, implementing the rate limiter as a Gin middleware would keep the routes cleaner.
3. **Unit Tests**: Add comprehensive tests with mocking for the store and service layers.
4. **Configuration**: Use a `.env` file or environment variables for port, rate limit count, and window size.
