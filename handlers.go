// Package main - handlers.go
// This file demonstrates RESTful CRUD operations (Create, Read, Update, Delete).
// LEARNING: REST API Design
// - Resources are nouns ("snippets"), not verbs ("executeSnippet")
// - HTTP methods indicate actions: GET (read), POST (create), PUT (update), DELETE (delete)
// - URLs represent resource hierarchies: /snippets, /snippets/{id}
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"
	"github.com/sirupsen/logrus"
)

// LEARNING: Domain Models
// Snippet represents a Go code snippet resource.
// In REST, this is the "resource" we're managing.
type Snippet struct {
	ID          string    `json:"id"`          // Unique identifier
	Title       string    `json:"title"`       // Human-readable title
	Code        string    `json:"code"`        // Go source code
	Description string    `json:"description"` // What does this code do?
	CreatedAt   time.Time `json:"createdAt"`   // When was it created
	UpdatedAt   time.Time `json:"updatedAt"`   // When was it last modified
}

// LEARNING: Request DTOs (Data Transfer Objects)
// Separate request structures from domain models for validation and flexibility.
type CreateSnippetRequest struct {
	Title       string `json:"title"`
	Code        string `json:"code"`
	Description string `json:"description"`
}

type UpdateSnippetRequest struct {
	Title       string `json:"title,omitempty"`       // Optional - only update if provided
	Code        string `json:"code,omitempty"`        // Optional
	Description string `json:"description,omitempty"` // Optional
}

// LEARNING: Action Request (non-CRUD operation)
// Some operations don't fit CRUD - they're actions on resources.
// POST /snippets/{id}/execute is better than POST /execute
type ExecuteSnippetRequest struct {
	Timeout int `json:"timeout,omitempty"` // Optional timeout in seconds (max 5)
}

type ExecuteSnippetResponse struct {
	Output        string `json:"output"`
	Errors        string `json:"errors"`
	ExecutionTime int64  `json:"executionTime"` // milliseconds
}

type HealthResponse struct {
	Status    string `json:"status"`
	Timestamp string `json:"timestamp"`
	Version   string `json:"version"`
}

// LEARNING: In-Memory Storage
// For simplicity, we use in-memory storage with a mutex for thread safety.
// In production, you'd use a database (PostgreSQL, MongoDB, etc.)
var (
	snippets   = make(map[string]*Snippet) // Map of ID -> Snippet
	snippetsMu sync.RWMutex                // Protects concurrent access
	nextID     = 1                         // Simple ID counter
)

// Health check handler
func healthHandler(w http.ResponseWriter, r *http.Request) {
	render.Render(w, r, successResponse(HealthResponse{
		Status:    "healthy",
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Version:   "1.0.0",
	}))
}

// ============================================================================
// CRUD Operations for Snippets Resource
// ============================================================================

// CREATE - POST /snippets
// LEARNING: RESTful Create Pattern
// - Use POST to create new resources
// - Return 201 Created with Location header pointing to new resource
// - Include the created resource in response body
func createSnippetHandler(w http.ResponseWriter, r *http.Request) {
	var req CreateSnippetRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		render.Status(r, http.StatusBadRequest)
		render.Render(w, r, errorResponse("Invalid request body"))
		return
	}

	// Validate required fields
	if strings.TrimSpace(req.Title) == "" {
		render.Status(r, http.StatusBadRequest)
		render.Render(w, r, errorResponse("Title is required"))
		return
	}
	if strings.TrimSpace(req.Code) == "" {
		render.Status(r, http.StatusBadRequest)
		render.Render(w, r, errorResponse("Code is required"))
		return
	}

	// Validate Go code
	if err := validateGoCode(req.Code); err != nil {
		render.Status(r, http.StatusBadRequest)
		render.Render(w, r, errorResponse(fmt.Sprintf("Invalid Go code: %v", err)))
		return
	}

	// Create snippet
	snippetsMu.Lock()
	snippet := &Snippet{
		ID:          fmt.Sprintf("snippet-%d", nextID),
		Title:       req.Title,
		Code:        req.Code,
		Description: req.Description,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	snippets[snippet.ID] = snippet
	nextID++
	snippetsMu.Unlock()

	// LEARNING: HTTP Status Codes
	// 201 Created indicates successful resource creation
	render.Status(r, http.StatusCreated)

	// LEARNING: Location Header
	// REST best practice: return URL of newly created resource
	w.Header().Set("Location", fmt.Sprintf("/snippets/%s", snippet.ID))

	render.Render(w, r, successResponse(snippet))
}

// READ (List) - GET /snippets
// LEARNING: RESTful List Pattern
// - GET on collection returns all resources
// - In production, implement pagination (limit, offset, cursors)
// - Consider filtering, sorting, and field selection
func listSnippetsHandler(w http.ResponseWriter, r *http.Request) {
	snippetsMu.RLock()
	defer snippetsMu.RUnlock()

	// Convert map to slice for JSON array response
	snippetList := make([]*Snippet, 0, len(snippets))
	for _, snippet := range snippets {
		snippetList = append(snippetList, snippet)
	}

	render.Render(w, r, successResponse(map[string]interface{}{
		"snippets": snippetList,
		"count":    len(snippetList),
	}))
}

// READ (Single) - GET /snippets/{id}
// LEARNING: RESTful Get Pattern
// - GET with ID returns single resource
// - Return 404 if resource doesn't exist
// - URL parameters extracted with chi.URLParam
func getSnippetHandler(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	snippetsMu.RLock()
	snippet, exists := snippets[id]
	snippetsMu.RUnlock()

	if !exists {
		render.Status(r, http.StatusNotFound)
		render.Render(w, r, errorResponse(fmt.Sprintf("Snippet %s not found", id)))
		return
	}

	render.Render(w, r, successResponse(snippet))
}

// UPDATE - PUT /snippets/{id}
// LEARNING: RESTful Update Pattern
// - PUT replaces entire resource (use PATCH for partial updates)
// - Return 200 OK with updated resource
// - Return 404 if resource doesn't exist
func updateSnippetHandler(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var req UpdateSnippetRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		render.Status(r, http.StatusBadRequest)
		render.Render(w, r, errorResponse("Invalid request body"))
		return
	}

	snippetsMu.Lock()
	defer snippetsMu.Unlock()

	snippet, exists := snippets[id]
	if !exists {
		render.Status(r, http.StatusNotFound)
		render.Render(w, r, errorResponse(fmt.Sprintf("Snippet %s not found", id)))
		return
	}

	// Update only provided fields (partial update - more like PATCH)
	if req.Title != "" {
		snippet.Title = req.Title
	}
	if req.Code != "" {
		// Validate new code
		if err := validateGoCode(req.Code); err != nil {
			render.Status(r, http.StatusBadRequest)
			render.Render(w, r, errorResponse(fmt.Sprintf("Invalid Go code: %v", err)))
			return
		}
		snippet.Code = req.Code
	}
	if req.Description != "" {
		snippet.Description = req.Description
	}
	snippet.UpdatedAt = time.Now()

	render.Render(w, r, successResponse(snippet))
}

// DELETE - DELETE /snippets/{id}
// LEARNING: RESTful Delete Pattern
// - DELETE removes resource
// - Return 204 No Content on success (no body needed)
// - Return 404 if resource doesn't exist
func deleteSnippetHandler(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	snippetsMu.Lock()
	defer snippetsMu.Unlock()

	if _, exists := snippets[id]; !exists {
		render.Status(r, http.StatusNotFound)
		render.Render(w, r, errorResponse(fmt.Sprintf("Snippet %s not found", id)))
		return
	}

	delete(snippets, id)

	// LEARNING: 204 No Content
	// Successful DELETE typically returns 204 with no response body
	render.Status(r, http.StatusNoContent)
}

// ============================================================================
// Non-CRUD Actions on Resources
// ============================================================================

// EXECUTE - POST /snippets/{id}/execute
// LEARNING: Resource Actions in REST
// - Some operations are actions, not CRUD (execute, archive, publish)
// - Use POST to /resource/{id}/action pattern
// - This is better than /execute-snippet or /executeSnippet endpoints
func executeSnippetHandler(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	// Get snippet
	snippetsMu.RLock()
	snippet, exists := snippets[id]
	snippetsMu.RUnlock()

	if !exists {
		render.Status(r, http.StatusNotFound)
		render.Render(w, r, errorResponse(fmt.Sprintf("Snippet %s not found", id)))
		return
	}

	// Parse optional request body
	var req ExecuteSnippetRequest
	json.NewDecoder(r.Body).Decode(&req) // Ignore errors for optional body

	timeout := 5 * time.Second
	if req.Timeout > 0 && req.Timeout <= 5 {
		timeout = time.Duration(req.Timeout) * time.Second
	}

	startTime := time.Now()

	// Create temporary directory for execution
	tmpDir, err := os.MkdirTemp("", "go-playground-*")
	if err != nil {
		logrus.WithError(err).Error("Failed to create temp directory")
		render.Status(r, http.StatusInternalServerError)
		render.Render(w, r, errorResponse("Internal server error"))
		return
	}
	defer os.RemoveAll(tmpDir)

	// Write code to temporary file
	codeFile := filepath.Join(tmpDir, "main.go")
	if err := os.WriteFile(codeFile, []byte(snippet.Code), 0644); err != nil {
		logrus.WithError(err).Error("Failed to write code file")
		render.Status(r, http.StatusInternalServerError)
		render.Render(w, r, errorResponse("Internal server error"))
		return
	}

	// Initialize Go module
	initCmd := exec.Command("go", "mod", "init", "playground")
	initCmd.Dir = tmpDir
	initCmd.Run() // Ignore errors

	// Compile and run with timeout
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	runCmd := exec.CommandContext(ctx, "go", "run", "main.go")
	runCmd.Dir = tmpDir
	runCmd.Env = os.Environ()

	var stdout, stderr bytes.Buffer
	runCmd.Stdout = &stdout
	runCmd.Stderr = &stderr

	err = runCmd.Run()
	executionTime := time.Since(startTime).Milliseconds()

	var output, errors string
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			errors = fmt.Sprintf("Execution timeout exceeded (%v seconds)", timeout.Seconds())
		} else {
			errors = stderr.String()
			if errors == "" {
				errors = err.Error()
			}
		}
	} else {
		output = stdout.String()
	}

	render.Render(w, r, successResponse(ExecuteSnippetResponse{
		Output:        output,
		Errors:        errors,
		ExecutionTime: executionTime,
	}))
}

// ============================================================================
// Helper Functions
// ============================================================================

// LEARNING: Input Validation and Security
// validateGoCode performs basic validation and sanitization to prevent code injection.
// In production, use more robust sandboxing (Docker containers, VMs, or services like gVisor).
func validateGoCode(code string) error {
	// Check for dangerous patterns
	dangerousPatterns := []string{
		"import \"os/exec\"",
		"import \"syscall\"",
		"import \"unsafe\"",
		"exec.Command",
		"syscall.",
		"unsafe.",
		"runtime.",
		"reflect.",
	}

	codeLower := strings.ToLower(code)
	for _, pattern := range dangerousPatterns {
		if strings.Contains(codeLower, strings.ToLower(pattern)) {
			return fmt.Errorf("code contains restricted pattern: %s", pattern)
		}
	}

	// Check code length (prevent abuse)
	if len(code) > 100000 {
		return fmt.Errorf("code exceeds maximum length of 100,000 characters")
	}

	return nil
}
