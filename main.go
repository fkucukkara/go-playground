// Package main demonstrates a RESTful API implementation in Go.
// This educational example shows:
// - HTTP server setup with graceful shutdown
// - Middleware patterns (logging, rate limiting, validation)
// - RESTful routing with chi router
// - JSON request/response handling
// - Structured logging with logrus
// - Context usage for timeouts and cancellation
package main

import (
	// Standard library imports
	"context"   // For managing request lifecycle and cancellation
	"net/http"  // Core HTTP server and client functionality
	"os"        // OS-level operations (env vars, signals)
	"os/signal" // Signal handling for graceful shutdown
	"syscall"   // System call constants (SIGINT, SIGTERM)
	"time"      // Time operations for timeouts

	// Third-party imports
	"github.com/go-chi/chi/v5"            // Lightweight, idiomatic router for Go
	"github.com/go-chi/chi/v5/middleware" // Common HTTP middleware
	"github.com/go-chi/render"            // JSON rendering helpers
	"github.com/sirupsen/logrus"          // Structured logging library
)

func main() {
	// LEARNING: Structured Logging
	// Using logrus for structured logging helps with debugging in production.
	// JSON format makes logs machine-readable for log aggregation systems.
	logger := logrus.New()
	logger.SetFormatter(&logrus.JSONFormatter{}) // Outputs logs as JSON
	logger.SetLevel(logrus.InfoLevel)            // Only log Info level and above

	// LEARNING: Router Pattern
	// Chi is a lightweight router that's fully compatible with net/http.
	// It provides pattern matching, middleware chaining, and sub-routing.
	r := chi.NewRouter()

	// LEARNING: Middleware Pattern
	// Middleware functions wrap HTTP handlers to add cross-cutting concerns.
	// They execute in the order they're added (top to bottom).
	// Each middleware can modify the request/response or halt the chain.

	r.Use(middleware.RequestID)                          // Adds unique request ID for tracing
	r.Use(middleware.RealIP)                             // Gets client's real IP (handles proxies)
	r.Use(middleware.Logger)                             // Logs all requests with timing
	r.Use(middleware.Recoverer)                          // Recovers from panics and returns 500
	r.Use(render.SetContentType(render.ContentTypeJSON)) // Sets response content type
	r.Use(validateJSON)                                  // Custom middleware: validates JSON requests

	// LEARNING: Rate Limiting
	// Protects API from abuse by limiting requests per IP address.
	// This is crucial for public-facing APIs.
	r.Use(rateLimitMiddleware) // 100 requests/hour per IP

	// LEARNING: RESTful Routing
	// REST uses HTTP methods (GET, POST, PUT, DELETE) to indicate actions.
	// Routes are organized around resources (nouns), not actions (verbs).
	//
	// HTTP Methods and their meanings:
	// - GET: Retrieve data (safe, idempotent - no side effects)
	// - POST: Create new resource or trigger action (not idempotent)
	// - PUT: Update entire resource (idempotent)
	// - PATCH: Partial update (idempotent)
	// - DELETE: Remove resource (idempotent)

	r.Get("/health", healthHandler) // Health check endpoint

	// LEARNING: Resource-Based CRUD Routes
	// Instead of /executeCode, /formatCode (action-based, RPC-style)
	// We use /snippets (resource-based, RESTful style)
	//
	// Collection routes (operate on all snippets):
	r.Get("/snippets", listSnippetsHandler)   // List all snippets
	r.Post("/snippets", createSnippetHandler) // Create new snippet

	// Member routes (operate on single snippet):
	// Chi uses {id} syntax for URL parameters
	r.Get("/snippets/{id}", getSnippetHandler)       // Get one snippet
	r.Put("/snippets/{id}", updateSnippetHandler)    // Update snippet
	r.Delete("/snippets/{id}", deleteSnippetHandler) // Delete snippet

	// LEARNING: Resource Actions
	// Some operations are actions, not CRUD operations.
	// Use POST to /resource/{id}/action pattern (not /actionResource)
	r.Post("/snippets/{id}/execute", executeSnippetHandler) // Execute snippet code

	// LEARNING: API Documentation
	// Providing OpenAPI/Swagger specs helps API consumers understand your API.
	r.Get("/swagger.json", swaggerHandler)

	// LEARNING: Server Configuration
	// Environment variables provide flexible configuration without code changes.
	// This follows the 12-factor app methodology.
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080" // Default port for local development
	}

	// LEARNING: HTTP Server Best Practices
	// Always set timeouts to prevent resource exhaustion from slow clients.
	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      r,                // Our router handles all requests
		ReadTimeout:  15 * time.Second, // Max time to read request
		WriteTimeout: 15 * time.Second, // Max time to write response
		IdleTimeout:  60 * time.Second, // Max idle time between requests
	}

	// LEARNING: Concurrent Programming with Goroutines
	// Start server in a goroutine so we can listen for shutdown signals.
	// Goroutines are lightweight threads managed by Go's runtime.
	go func() {
		logger.WithField("port", port).Info("Starting Go Playground API server")
		// ListenAndServe blocks until the server stops
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.WithError(err).Fatal("Failed to start server")
		}
	}()

	// LEARNING: Graceful Shutdown
	// Handle OS signals (Ctrl+C, kill) to shutdown gracefully.
	// This allows in-flight requests to complete before stopping.
	quit := make(chan os.Signal, 1) // Buffered channel for signal
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit // Block until signal received

	logger.Info("Shutting down server...")

	// LEARNING: Context with Timeout
	// Give server 30 seconds to finish existing requests.
	// Context is Go's standard way to handle cancellation and deadlines.
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel() // Always call cancel to release resources

	if err := srv.Shutdown(ctx); err != nil {
		logger.WithError(err).Fatal("Server forced to shutdown")
	}

	logger.Info("Server exited")
}

// LEARNING: Struct Tags and JSON Serialization
// Struct tags control JSON serialization.
// `json:"fieldName"` - sets the JSON key name
// `omitempty` - omits field from JSON if zero value
type APIResponse struct {
	Success bool        `json:"success"`         // Always included
	Data    interface{} `json:"data,omitempty"`  // Omitted if nil
	Error   string      `json:"error,omitempty"` // Omitted if empty string
}

// LEARNING: Constructor Functions
// Go doesn't have constructors, but convention is to provide
// New* or factory functions to create properly initialized structs.
func successResponse(data interface{}) render.Renderer {
	return &APIResponse{
		Success: true,
		Data:    data,
		// Error is omitted (zero value)
	}
}

func errorResponse(err string) render.Renderer {
	return &APIResponse{
		Success: false,
		Error:   err,
		// Data is omitted (zero value)
	}
}

// LEARNING: Interface Implementation
// Render implements the render.Renderer interface.
// Interfaces in Go are satisfied implicitly - no "implements" keyword needed.
// This method is called before sending the response, allowing last-minute changes.
func (a *APIResponse) Render(w http.ResponseWriter, r *http.Request) error {
	// No modifications needed, but could set status codes or headers here
	return nil
}
