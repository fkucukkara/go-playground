# Go Playground API - Product Requirements Document

## Purpose
Create an educational Go REST API demonstrating CRUD operations and best practices. This project helps developers learn Go web development and RESTful API design through a practical code snippet management system.

## Core Features

### 1. Snippet Management (CRUD)
RESTful CRUD operations for managing Go code snippets:

- **CREATE** `POST /snippets`
  - Request: JSON with `title`, `code`, and `description`
  - Response: Created snippet with generated ID (201 Created)
  - Location header with new resource URL
  
- **READ (List)** `GET /snippets`
  - Response: Array of all snippets with count
  
- **READ (Single)** `GET /snippets/{id}`
  - Response: Single snippet details
  - Returns 404 if not found
  
- **UPDATE** `PUT /snippets/{id}`
  - Request: JSON with fields to update
  - Response: Updated snippet (200 OK)
  - Returns 404 if not found
  
- **DELETE** `DELETE /snippets/{id}`
  - Response: 204 No Content on success
  - Returns 404 if not found

### 2. Code Execution (Resource Action)
- **POST /snippets/{id}/execute**: Execute a snippet's Go code
  - Optional timeout parameter (max 5 seconds)
  - Response: JSON with `output`, `errors`, `executionTime`
  - Sandboxed execution with security restrictions
  - Memory and CPU limits

### 3. Health Check
- **GET /health**: API health status and version

### 4. API Documentation
- **GET /swagger.json**: OpenAPI/Swagger specification

## Technical Requirements
- **Language**: Go (1.21+)
- **Framework**: Chi router (lightweight, idiomatic)
- **Storage**: In-memory (map with mutex for thread safety)
- **Docker**: Containerized for easy deployment
- **Security**: 
  - Input validation and sanitization
  - Sandboxed execution
  - Rate limiting per IP (100 requests/hour)
  - Blocked dangerous imports (`os/exec`, `syscall`, `unsafe`)
- **Documentation**: OpenAPI/Swagger spec
- **Error Handling**: Consistent error responses with proper HTTP status codes
- **Logging**: Structured JSON logging with logrus
- **Testing**: Comprehensive test suite demonstrating Go testing patterns

## REST API Design Principles

This project follows REST best practices:

1. **Resource-Based URLs**: `/snippets` not `/getSnippets` or `/snippet-list`
2. **HTTP Methods for Actions**:
   - GET for reading (safe, idempotent)
   - POST for creating or actions (not idempotent)
   - PUT for updating (idempotent)
   - DELETE for removing (idempotent)
3. **Proper Status Codes**:
   - 200 OK - Successful GET/PUT
   - 201 Created - Successful POST creating resource
   - 204 No Content - Successful DELETE
   - 400 Bad Request - Validation error
   - 404 Not Found - Resource doesn't exist
   - 429 Too Many Requests - Rate limit exceeded
4. **Consistent Response Format**: All endpoints use same JSON structure
5. **Location Headers**: Created resources return Location header

## Data Model

```go
type Snippet struct {
    ID          string    // Unique identifier (auto-generated)
    Title       string    // Human-readable title
    Code        string    // Go source code
    Description string    // What the snippet does
    CreatedAt   time.Time // Creation timestamp
    UpdatedAt   time.Time // Last modification timestamp
}
```

## Response Format
All endpoints return JSON:
```json
{
  "success": true,
  "data": {...},
  "error": null
}
```

## Success Criteria
- ✅ Demonstrates complete CRUD operations following REST principles
- ✅ Code is well-documented with educational comments
- ✅ Includes comprehensive test suite
- ✅ Proper error handling with appropriate HTTP status codes
- ✅ Response time < 2 seconds for typical operations
- ✅ Thread-safe concurrent access with mutexes
- ✅ Security: rate limiting, input validation, sandboxed execution
- ✅ OpenAPI documentation for all endpoints
- ✅ Graceful shutdown handling
- ✅ Ready for learning and demonstration purposes

## Educational Value

This project teaches:
- RESTful API design patterns
- Go web development (http.Server, routing, middleware)
- Concurrency (goroutines, mutexes, channels)
- Error handling in Go
- HTTP best practices (status codes, headers, methods)
- Testing HTTP handlers
- Structured logging
- Docker containerization
- Security considerations for web APIs
