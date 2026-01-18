# Go Playground API - Learn REST APIs with Go

An educational REST API project demonstrating best practices for building web services in Go. Perfect for engineers learning Go or REST API development.

## 🎯 What You'll Learn

This project teaches you:

### Go Programming Concepts
- **HTTP Server**: Building production-ready web servers
- **Concurrency**: Goroutines, channels, and mutexes for thread-safe code
- **Error Handling**: Go's explicit error handling patterns
- **Context**: Request lifecycle management and cancellation
- **Struct Tags**: JSON serialization and validation
- **Interfaces**: Implicit interface satisfaction
- **Testing**: Unit tests, table-driven tests, and HTTP handler testing

### REST API Best Practices
- **CRUD Operations**: Create, Read, Update, Delete patterns
- **Resource-Based Routing**: RESTful URL design (`/snippets` not `/getSnippets`)
- **HTTP Methods**: Proper use of GET, POST, PUT, DELETE
- **Status Codes**: When to use 200, 201, 204, 400, 404, etc.
- **Request/Response Format**: Consistent JSON structures
- **API Documentation**: OpenAPI/Swagger specifications

### Web Development Patterns
- **Middleware**: Logging, rate limiting, validation
- **Graceful Shutdown**: Handling OS signals properly
- **Input Validation**: Security and data integrity
- **Rate Limiting**: Protecting against abuse
- **Structured Logging**: JSON logs for production systems

## 📚 Documentation

- **[LEARNING.md](LEARNING.md)** - Comprehensive guide to Go and REST concepts
- **[examples.md](examples.md)** - API usage examples with curl, JavaScript, Python
- **[PRD.md](PRD.md)** - Product requirements document

## Features

- **Complete CRUD API**: Manage Go code snippets (Create, Read, Update, Delete)
- **Code Execution**: Compile and run Go snippets with timeout protection
- **RESTful Design**: Resource-based routing following REST principles
- **Security**: Rate limiting (100 requests/hour per IP), input validation, code sanitization
- **Production Patterns**: Graceful shutdown, structured logging, error handling
- **Testing**: Comprehensive test suite demonstrating Go testing patterns
- **OpenAPI Documentation**: Swagger/OpenAPI 3.0 specification

## API Endpoints

### Snippet Management (CRUD)
- `GET /snippets` - List all code snippets
- `POST /snippets` - Create a new snippet
- `GET /snippets/{id}` - Get a specific snippet
- `PUT /snippets/{id}` - Update a snippet
- `DELETE /snippets/{id}` - Delete a snippet

### Actions
- `POST /snippets/{id}/execute` - Execute a snippet's code
- `GET /health` - Health check endpoint
- `GET /swagger.json` - OpenAPI specification

## Installation Guide

### Step 1: Install Go on Windows

If you don't have Go installed, follow these steps:

#### Option A: Using the Official Installer (Recommended)

1. **Download Go:**
   - Visit [https://go.dev/dl/](https://go.dev/dl/)
   - Download the Windows installer (e.g., `go1.21.x.windows-amd64.msi`)
   - Choose the latest version 1.21 or higher

2. **Run the Installer:**
   - Double-click the downloaded `.msi` file
   - Follow the installation wizard
   - The installer will automatically add Go to your system PATH

3. **Verify Installation:**
   Open PowerShell or Command Prompt and run:
   ```powershell
   go version
   ```
   You should see something like: `go version go1.21.x windows/amd64`

#### Option B: Using Chocolatey (If you have Chocolatey installed)

```powershell
choco install golang
```

#### Option C: Using Scoop (If you have Scoop installed)

```powershell
scoop install go
```

### Step 2: Verify Go Installation

After installing Go, verify everything is set up correctly:

```powershell
# Check Go version (should be 1.21 or higher)
go version

# Check Go environment
go env

# Verify Go is in your PATH
where.exe go
```

**Expected output:**
- `go version` should show a version number
- `go env` should show various Go environment variables
- `where.exe go` should show the path to the Go executable (usually `C:\Program Files\Go\bin\go.exe`)

### Step 3: Set Up the Project

1. **Navigate to the project directory:**
   ```powershell
   cd C:\Users\Fatih_Kucukkara\source\github\goPlayground
   ```
   (Or wherever you cloned/downloaded the project)

2. **Download project dependencies:**
   ```powershell
   go mod download
   ```
   
   **What does this do?**
   - Reads the `go.mod` file which lists all required packages
   - Downloads all dependencies (like `chi`, `logrus`, etc.) to your local cache
   - Creates a `go.sum` file (if it doesn't exist) with checksums for security

3. **Tidy up dependencies (optional but recommended):**
   ```powershell
   go mod tidy
   ```
   
   **What does this do?**
   - Adds any missing dependencies
   - Removes unused dependencies
   - Updates `go.mod` and `go.sum` files
   - Ensures your module dependencies match your code

### Step 4: Run the Server

Start the API server:

```powershell
go run .
```

**What does this do?**
- Compiles all `.go` files in the current directory
- Runs the compiled program
- Starts the HTTP server on port 8080

You should see output like:
```
{"level":"info","msg":"Starting Go Playground API server","port":"8080"}
```

### Step 5: Test the API

Open a new PowerShell window and test the health endpoint:

```powershell
# Test health endpoint
curl http://localhost:8080/health

# Or using Invoke-WebRequest (PowerShell native)
Invoke-WebRequest -Uri http://localhost:8080/health -Method GET
```

You should receive a JSON response indicating the API is healthy.

## Quick Start (For Users with Go Already Installed)

If you already have Go 1.21+ installed:

1. **Clone or navigate to the project:**
   ```powershell
   cd goPlayground
   ```

2. **Download dependencies:**
   ```powershell
   go mod download
   ```

3. **Run the server:**
   ```powershell
   go run .
   ```

The API will be available at `http://localhost:8080`

## Quick Examples

### Create a Snippet
```bash
curl -X POST http://localhost:8080/snippets \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Hello World",
    "code": "package main\n\nimport \"fmt\"\n\nfunc main() {\n\tfmt.Println(\"Hello, World!\")\n}",
    "description": "My first Go program"
  }'
```

### List All Snippets
```bash
curl http://localhost:8080/snippets
```

### Get a Specific Snippet
```bash
curl http://localhost:8080/snippets/snippet-1
```

### Execute a Snippet
```bash
curl -X POST http://localhost:8080/snippets/snippet-1/execute \
  -H "Content-Type: application/json"
```

### Update a Snippet
```bash
curl -X PUT http://localhost:8080/snippets/snippet-1 \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Updated Title",
    "code": "package main\n\nfunc main() { println(\"Updated!\") }"
  }'
```

### Delete a Snippet
```bash
curl -X DELETE http://localhost:8080/snippets/snippet-1
```

For more examples, see [examples.md](examples.md).

### Docker Deployment

1. Build and run with Docker Compose:
```bash
docker-compose up --build
```

2. Or build and run manually:
```bash
docker build -t go-playground-api .
docker run -p 8080:8080 go-playground-api
```

## Running Tests

```powershell
# Run all tests
go test

# Verbose output
go test -v

# With coverage
go test -cover

# Generate coverage report
go test -coverprofile=coverage.out
go tool cover -html=coverage.out

# Run benchmarks
go test -bench=.
```

## Response Format

All endpoints return a consistent JSON response:

```json
{
  "success": true|false,
  "data": {...},
  "error": "error message (if any)"
}
```

### Example Success Response
```json
{
  "success": true,
  "data": {
    "id": "snippet-1",
    "title": "Hello World",
    "code": "package main...",
    "description": "My first program",
    "createdAt": "2026-01-18T12:00:00Z",
    "updatedAt": "2026-01-18T12:00:00Z"
  }
}
```

### Example Error Response
```json
{
  "success": false,
  "error": "Snippet snippet-999 not found"
}
```

## Environment Variables

- `PORT`: Server port (default: 8080)

## Security Features

- **Rate Limiting**: 100 requests per hour per IP address
- **Input Validation**: Code sanitization and validation
- **Restricted Imports**: Blocks dangerous packages like `os/exec`, `syscall`, `unsafe`
- **Timeout Protection**: 5-second execution timeout (configurable per request)
- **Code Length Limits**: Maximum 100,000 characters per snippet

## Troubleshooting

### "go: command not found" or "go is not recognized"

**Problem:** Go is not installed or not in your PATH.

**Solution:**
1. Verify Go is installed: Check if `C:\Program Files\Go\bin` exists
2. Add Go to PATH manually:
   - Open System Properties → Environment Variables
   - Edit the "Path" variable under "System variables"
   - Add `C:\Program Files\Go\bin` if it's missing
   - Restart your terminal/PowerShell
3. Reinstall Go if needed

### "cannot find module providing package"

**Problem:** Dependencies are not downloaded.

**Solution:**
```powershell
go mod download
go mod tidy
```

### Port 8080 already in use

**Problem:** Another application is using port 8080.

**Solution:**
- Stop the other application, or
- Use a different port by setting the `PORT` environment variable:
  ```powershell
  $env:PORT="3000"
  go run .
  ```

### "go.mod file not found"

**Problem:** You're not in the project directory.

**Solution:**
```powershell
cd C:\Users\Fatih_Kucukkara\source\github\goPlayground
```

## Understanding Go Commands

Here's what the common Go commands do:

- **`go version`** - Shows your Go installation version
- **`go env`** - Shows Go environment variables and paths
- **`go mod download`** - Downloads all dependencies listed in `go.mod`
- **`go mod tidy`** - Adds missing and removes unused dependencies
- **`go mod verify`** - Verifies dependencies haven't been modified
- **`go run .`** - Compiles and runs Go code in current directory
- **`go build`** - Compiles Go code into an executable
- **`go test ./...`** - Runs all tests in the project

## Development

### Project Structure

```
.
├── main.go          # Application entry point and routing
├── handlers.go      # API endpoint handlers
├── middleware.go    # Middleware (rate limiting, validation)
├── swagger.go       # OpenAPI specification
├── go.mod           # Go module dependencies (like package.json for Node.js)
├── go.sum           # Dependency checksums (auto-generated)
├── Dockerfile       # Docker build configuration
├── docker-compose.yml # Docker Compose configuration
└── README.md        # This file
```

### Running Tests

```powershell
go test ./...
```

### Building an Executable

Create a standalone executable:

```powershell
go build -o go-playground-api.exe .
```

This creates `go-playground-api.exe` which you can run directly:
```powershell
.\go-playground-api.exe
```

## License

MIT License - feel free to use this project for learning and experimentation.

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.
