// Package main - middleware.go
// This file demonstrates middleware patterns in Go web applications.
//
// LEARNING: Middleware
// Middleware are functions that wrap HTTP handlers to add functionality.
// They follow the pattern: func(http.Handler) http.Handler
// Use cases: logging, authentication, rate limiting, CORS, validation
package main

import (
	"net/http"
	"time"

	"github.com/go-chi/httprate"
	"github.com/go-chi/render"
)

// LEARNING: Rate Limiting Middleware
// Rate limiting prevents abuse by restricting requests per time period.
// This protects your API from:
// - Denial of Service (DoS) attacks
// - Brute force attempts
// - Accidental infinite loops in client code
// - Resource exhaustion
//
// Pattern: 100 requests per hour per IP address
func rateLimitMiddleware(next http.Handler) http.Handler {
	return httprate.Limit(
		100,         // Maximum requests
		1*time.Hour, // Time window
		// LEARNING: Key Function
		// Determines what to rate limit by (usually IP, user ID, or API key)
		httprate.WithKeyFuncs(func(r *http.Request) (string, error) {
			// Get client IP address
			ip := r.RemoteAddr

			// LEARNING: Reverse Proxy Headers
			// When behind a proxy/load balancer, use X-Forwarded-For header
			// for the real client IP (not the proxy's IP)
			if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
				ip = forwarded
			}
			return ip, nil
		}),
	)(next)
}

// LEARNING: Content-Type Validation Middleware
// Validates that POST/PUT/PATCH requests have correct Content-Type header.
// This prevents:
// - Malformed request parsing
// - Content type confusion attacks
// - Client errors (helps developers catch mistakes early)
//
// Best Practice: Fail fast with clear error messages
func validateJSON(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Only validate methods that typically have request bodies
		if r.Method == "POST" || r.Method == "PUT" || r.Method == "PATCH" {
			contentType := r.Header.Get("Content-Type")

			// LEARNING: Error Handling in Middleware
			// When validation fails, return error and stop the chain
			// Don't call next.ServeHTTP() - request ends here
			if contentType != "application/json" {
				// Set appropriate status code
				w.WriteHeader(http.StatusUnsupportedMediaType)

				// Return consistent error format
				render.Render(w, r, errorResponse("Content-Type must be application/json"))
				return // Stop here - don't call next handler
			}
		}

		// LEARNING: Middleware Chain
		// If validation passes, call next handler in the chain
		next.ServeHTTP(w, r)
	})
}
