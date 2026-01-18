# Learning Go and REST APIs

This document explains the key concepts demonstrated in this Go Playground API project. Use it as a study guide alongside the code.

## Table of Contents
1. [REST API Principles](#rest-api-principles)
2. [Go Web Development Concepts](#go-web-development-concepts)
3. [HTTP Methods and Status Codes](#http-methods-and-status-codes)
4. [Project Structure](#project-structure)
5. [Key Go Patterns](#key-go-patterns)
6. [Security Considerations](#security-considerations)

---

## REST API Principles

### What is REST?

REST (Representational State Transfer) is an architectural style for building web APIs. Key principles:

1. **Resource-Based**: Everything is a resource (noun), not an action (verb)
   - ✅ Good: `GET /snippets`, `POST /snippets`
   - ❌ Bad: `GET /getSnippets`, `POST /createSnippet`

2. **HTTP Methods Indicate Actions**:
   - `GET` - Read/retrieve data
   - `POST` - Create new resource
   - `PUT` - Update entire resource
   - `PATCH` - Update part of resource
   - `DELETE` - Remove resource

3. **Stateless**: Each request contains all information needed (no server-side session)

4. **Uniform Interface**: Consistent URL patterns and response formats

### CRUD Operations

CRUD stands for Create, Read, Update, Delete - the four basic operations on data:

| Operation | HTTP Method | URL Pattern | Example |
|-----------|-------------|-------------|---------|
| **Create** | POST | `/resources` | `POST /snippets` |
| **Read (List)** | GET | `/resources` | `GET /snippets` |
| **Read (One)** | GET | `/resources/{id}` | `GET /snippets/snippet-1` |
| **Update** | PUT/PATCH | `/resources/{id}` | `PUT /snippets/snippet-1` |
| **Delete** | DELETE | `/resources/{id}` | `DELETE /snippets/snippet-1` |

### Resource Actions (Non-CRUD)

Not every operation fits CRUD. For actions on resources:
- Pattern: `POST /resources/{id}/action`
- Example: `POST /snippets/snippet-1/execute`

This is cleaner than:
- ❌ `/execute-snippet`
- ❌ `/executeSnippet`
- ❌ `/execute?snippetId=1`

---

## Go Web Development Concepts

### 1. HTTP Server Basics

```go
// Creating an HTTP server
srv := &http.Server{
    Addr:         ":8080",
    Handler:      router,
    ReadTimeout:  15 * time.Second,  // Prevent slow clients
    WriteTimeout: 15 * time.Second,  // Prevent slow responses
    IdleTimeout:  60 * time.Second,  // Connection keep-alive
}
```

**Key Points:**
- Always set timeouts to prevent resource exhaustion
- `Handler` is where all requests are routed
- Port 8080 is convention for local development

### 2. Router (Chi)

```go
r := chi.NewRouter()
r.Get("/path", handlerFunc)   // GET requests
r.Post("/path", handlerFunc)  // POST requests
r.Put("/path", handlerFunc)   // PUT requests
```

**Why Chi?**
- Lightweight and fast
- Compatible with standard `net/http`
- Great middleware support
- URL parameter extraction: `chi.URLParam(r, "id")`

### 3. Middleware Pattern

Middleware wraps HTTP handlers to add cross-cutting concerns:

```go
func middleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // Before handling request
        log.Println("Before")
        
        next.ServeHTTP(w, r)  // Call next handler
        
        // After handling request
        log.Println("After")
    })
}
```

**Common Middleware:**
- Logging
- Authentication
- Rate limiting
- CORS headers
- Request validation

**Execution Order:**
Middleware executes in the order added:
```go
r.Use(middleware1)  // Runs first
r.Use(middleware2)  // Runs second
r.Use(middleware3)  // Runs third
```

### 4. Handler Functions

HTTP handlers in Go have this signature:
```go
func handlerName(w http.ResponseWriter, r *http.Request)
```

- `w http.ResponseWriter` - Write response (status, headers, body)
- `r *http.Request` - Read request (method, URL, headers, body)

### 5. JSON Handling

**Decoding Request:**
```go
var req RequestStruct
err := json.NewDecoder(r.Body).Decode(&req)
```

**Encoding Response:**
```go
w.Header().Set("Content-Type", "application/json")
json.NewEncoder(w).Encode(response)
```

Or using chi/render:
```go
render.Render(w, r, responseStruct)
```

---

## HTTP Methods and Status Codes

### HTTP Methods

| Method | Purpose | Idempotent? | Safe? |
|--------|---------|-------------|-------|
| **GET** | Retrieve data | ✅ Yes | ✅ Yes |
| **POST** | Create resource or action | ❌ No | ❌ No |
| **PUT** | Update entire resource | ✅ Yes | ❌ No |
| **PATCH** | Partial update | ✅ Yes | ❌ No |
| **DELETE** | Remove resource | ✅ Yes | ❌ No |

**Idempotent**: Multiple identical requests have same effect as single request
**Safe**: No side effects (doesn't modify server state)

### HTTP Status Codes

| Code | Name | When to Use |
|------|------|-------------|
| **200** | OK | Successful GET, PUT, or POST with response body |
| **201** | Created | Successful POST that created a new resource |
| **204** | No Content | Successful DELETE or operation with no response body |
| **400** | Bad Request | Invalid request (validation error, malformed JSON) |
| **404** | Not Found | Resource doesn't exist |
| **409** | Conflict | Resource already exists or conflict with current state |
| **429** | Too Many Requests | Rate limit exceeded |
| **500** | Internal Server Error | Unexpected server error |

---

## Project Structure

```
goPlayground/
├── main.go           # Server setup, routing, graceful shutdown
├── handlers.go       # HTTP handlers (CRUD operations)
├── middleware.go     # Custom middleware (rate limiting, validation)
├── swagger.go        # OpenAPI/Swagger documentation
├── go.mod           # Go module dependencies
├── Dockerfile       # Container configuration
├── README.md        # Setup and usage instructions
├── LEARNING.md      # This file - learning guide
└── examples.md      # API usage examples
```

### File Responsibilities

**main.go:**
- Application entry point
- Server configuration
- Route registration
- Middleware setup
- Graceful shutdown

**handlers.go:**
- Business logic
- Request validation
- Response formatting
- CRUD operations

**middleware.go:**
- Cross-cutting concerns
- Rate limiting
- Input validation
- Logging

---

## Key Go Patterns

### 1. Error Handling

Go uses explicit error handling (no exceptions):

```go
result, err := doSomething()
if err != nil {
    // Handle error
    log.Printf("Error: %v", err)
    return err
}
// Use result
```

**Best Practices:**
- Always check errors
- Return errors up the call stack
- Add context: `fmt.Errorf("failed to create user: %w", err)`
- Log at boundaries (HTTP handlers, main)

### 2. Struct Tags

Control JSON serialization:

```go
type Snippet struct {
    ID    string `json:"id"`              // JSON key: "id"
    Title string `json:"title,omitempty"`  // Omit if empty
    Code  string `json:"-"`                // Never serialize
}
```

### 3. Pointers

Use pointers for:
- Large structs (avoid copying)
- Methods that modify the receiver
- Indicating "optional" (nil means not provided)

```go
func (s *Snippet) Update() {  // Pointer receiver can modify
    s.UpdatedAt = time.Now()
}
```

### 4. Goroutines and Concurrency

```go
// Start goroutine (lightweight thread)
go func() {
    // Runs concurrently
}()
```

**Synchronization:**
- `sync.Mutex` - Mutual exclusion lock
- `sync.RWMutex` - Read/write lock (multiple readers OR one writer)
- Channels - Communication between goroutines

### 5. Context

Context manages request lifetime, cancellation, and timeouts:

```go
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()  // Always call cancel

// Pass context to functions
result, err := doWorkWithContext(ctx)
```

### 6. Defer

Defer runs when function returns (cleanup):

```go
file, err := os.Open("file.txt")
if err != nil {
    return err
}
defer file.Close()  // Ensures file is closed

// Do work with file...
// file.Close() called automatically on return
```

### 7. Interfaces

Interfaces are satisfied implicitly:

```go
// Define interface
type Reader interface {
    Read(p []byte) (n int, err error)
}

// Any type with Read method implements Reader automatically
type MyReader struct{}
func (m MyReader) Read(p []byte) (n int, err error) {
    // Implementation
    return 0, nil
}
```

---

## Security Considerations

### 1. Input Validation

Always validate user input:
- Check required fields
- Validate data types and formats
- Sanitize for dangerous patterns
- Set size limits

```go
if strings.TrimSpace(req.Code) == "" {
    return errors.New("code is required")
}
if len(req.Code) > 100000 {
    return errors.New("code too large")
}
```

### 2. Rate Limiting

Protect against abuse:
- Limit requests per IP
- Use token bucket or sliding window algorithms
- Return 429 (Too Many Requests) when exceeded

### 3. Timeouts

Prevent resource exhaustion:
- Request timeouts (ReadTimeout, WriteTimeout)
- Operation timeouts (code execution, database queries)
- Use `context.WithTimeout`

### 4. Sandboxing

When executing user code:
- Use Docker containers
- Set memory limits
- Set CPU limits
- Restrict network access
- Block dangerous imports (`os/exec`, `syscall`, `unsafe`)

### 5. HTTPS

In production:
- Always use HTTPS (TLS/SSL)
- Redirect HTTP to HTTPS
- Use valid certificates (Let's Encrypt)

---

## Common Patterns in This Project

### 1. Consistent Response Format

All endpoints return:
```json
{
    "success": true,
    "data": { ... },
    "error": null
}
```

This makes client-side handling easier.

### 2. Structured Logging

Using logrus for structured logs:
```go
logger.WithFields(logrus.Fields{
    "user_id": userID,
    "action": "create_snippet",
}).Info("Snippet created")
```

### 3. Graceful Shutdown

Handle OS signals to shutdown cleanly:
```go
quit := make(chan os.Signal, 1)
signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
<-quit  // Wait for signal

// Graceful shutdown with timeout
ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
defer cancel()
srv.Shutdown(ctx)
```

### 4. In-Memory Storage with Mutex

```go
var (
    snippets   = make(map[string]*Snippet)
    snippetsMu sync.RWMutex
)

// Writing
snippetsMu.Lock()
snippets[id] = snippet
snippetsMu.Unlock()

// Reading
snippetsMu.RLock()
snippet := snippets[id]
snippetsMu.RUnlock()
```

---

## Next Steps

After understanding this project, explore:

1. **Database Integration**: Replace in-memory storage with PostgreSQL, MySQL, or MongoDB
2. **Authentication**: Add JWT or OAuth2
3. **Testing**: Write unit and integration tests
4. **Pagination**: Add limit/offset to list endpoints
5. **Filtering & Sorting**: Query parameters for flexible data retrieval
6. **Caching**: Add Redis for frequently accessed data
7. **Deployment**: Deploy to cloud (AWS, Google Cloud, Azure)
8. **Monitoring**: Add metrics (Prometheus) and tracing (Jaeger)

## Resources

- [Go Official Documentation](https://go.dev/doc/)
- [Effective Go](https://go.dev/doc/effective_go)
- [Go by Example](https://gobyexample.com/)
- [Chi Router](https://github.com/go-chi/chi)
- [REST API Tutorial](https://restfulapi.net/)
- [HTTP Status Codes](https://httpstatuses.com/)
