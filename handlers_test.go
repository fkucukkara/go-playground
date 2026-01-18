// Package main - handlers_test.go
// This file demonstrates Go testing patterns for HTTP handlers and REST APIs.
//
// LEARNING: Go Testing
// - Test files end with _test.go
// - Test functions start with Test and take *testing.T
// - Run tests with: go test or go test -v (verbose)
// - Table-driven tests are idiomatic in Go
package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
)

// LEARNING: Test Helper Functions
// Extract common test setup into helper functions to reduce duplication.

// setupRouter creates a test router with all routes configured
func setupRouter() *chi.Mux {
	r := chi.NewRouter()
	r.Get("/health", healthHandler)
	r.Get("/snippets", listSnippetsHandler)
	r.Post("/snippets", createSnippetHandler)
	r.Get("/snippets/{id}", getSnippetHandler)
	r.Put("/snippets/{id}", updateSnippetHandler)
	r.Delete("/snippets/{id}", deleteSnippetHandler)
	r.Post("/snippets/{id}/execute", executeSnippetHandler)
	return r
}

// resetSnippets clears the in-memory storage between tests
func resetSnippets() {
	snippetsMu.Lock()
	snippets = make(map[string]*Snippet)
	nextID = 1
	snippetsMu.Unlock()
}

// LEARNING: Testing HTTP Handlers
// Use httptest package to test HTTP handlers without starting a real server.

// TestHealthHandler tests the health check endpoint
func TestHealthHandler(t *testing.T) {
	// LEARNING: httptest.NewRecorder
	// Creates a ResponseRecorder that implements http.ResponseWriter
	// and records what was written for assertions
	req := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()

	// Call handler directly
	healthHandler(w, req)

	// LEARNING: Response Assertions
	// Check status code, content type, and response body

	// Assert status code
	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	// Assert content type
	contentType := w.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("Expected Content-Type application/json, got %s", contentType)
	}

	// Decode and assert response
	var response APIResponse
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if !response.Success {
		t.Error("Expected success: true")
	}

	// Check nested data
	data, ok := response.Data.(map[string]interface{})
	if !ok {
		t.Fatal("Expected data to be a map")
	}

	if data["status"] != "healthy" {
		t.Errorf("Expected status: healthy, got %v", data["status"])
	}
}

// LEARNING: Table-Driven Tests
// Test multiple scenarios with the same test logic using a slice of test cases.
func TestCreateSnippet(t *testing.T) {
	resetSnippets() // Clean state before tests

	// Define test cases
	tests := []struct {
		name           string
		requestBody    interface{}
		expectedStatus int
		expectError    bool
	}{
		{
			name: "Valid snippet",
			requestBody: CreateSnippetRequest{
				Title:       "Hello World",
				Code:        "package main\n\nimport \"fmt\"\n\nfunc main() {\n\tfmt.Println(\"Hello\")\n}",
				Description: "A simple hello world program",
			},
			expectedStatus: http.StatusCreated,
			expectError:    false,
		},
		{
			name: "Missing title",
			requestBody: CreateSnippetRequest{
				Code: "package main\n\nfunc main() {}",
			},
			expectedStatus: http.StatusBadRequest,
			expectError:    true,
		},
		{
			name: "Missing code",
			requestBody: CreateSnippetRequest{
				Title: "Empty snippet",
			},
			expectedStatus: http.StatusBadRequest,
			expectError:    true,
		},
		{
			name: "Invalid code - dangerous pattern",
			requestBody: CreateSnippetRequest{
				Title: "Dangerous code",
				Code:  "package main\n\nimport \"os/exec\"\n\nfunc main() {}",
			},
			expectedStatus: http.StatusBadRequest,
			expectError:    true,
		},
	}

	router := setupRouter()

	// LEARNING: Subtests
	// Run each test case as a subtest for better output organization
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Encode request body
			body, _ := json.Marshal(tt.requestBody)
			req := httptest.NewRequest("POST", "/snippets", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			// Execute request
			router.ServeHTTP(w, req)

			// Assert status code
			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, w.Code)
			}

			// Decode response
			var response APIResponse
			if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
				t.Fatalf("Failed to decode response: %v", err)
			}

			// Assert error field
			hasError := response.Error != ""
			if hasError != tt.expectError {
				t.Errorf("Expected error: %v, got error: %v (%s)",
					tt.expectError, hasError, response.Error)
			}

			// For successful creation, check Location header
			if !tt.expectError {
				location := w.Header().Get("Location")
				if location == "" {
					t.Error("Expected Location header for created resource")
				}
			}
		})
	}
}

// TestListSnippets tests listing all snippets
func TestListSnippets(t *testing.T) {
	resetSnippets()
	router := setupRouter()

	// Test empty list
	t.Run("Empty list", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/snippets", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", w.Code)
		}

		var response APIResponse
		json.NewDecoder(w.Body).Decode(&response)

		data := response.Data.(map[string]interface{})
		count := data["count"].(float64) // JSON numbers decode to float64
		if count != 0 {
			t.Errorf("Expected count 0, got %v", count)
		}
	})

	// Add a snippet
	snippet := &Snippet{
		ID:    "snippet-1",
		Title: "Test Snippet",
		Code:  "package main\n\nfunc main() {}",
	}
	snippets[snippet.ID] = snippet

	// Test non-empty list
	t.Run("Non-empty list", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/snippets", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", w.Code)
		}

		var response APIResponse
		json.NewDecoder(w.Body).Decode(&response)

		data := response.Data.(map[string]interface{})
		count := data["count"].(float64)
		if count != 1 {
			t.Errorf("Expected count 1, got %v", count)
		}
	})
}

// TestGetSnippet tests retrieving a single snippet
func TestGetSnippet(t *testing.T) {
	resetSnippets()
	router := setupRouter()

	// Add test snippet
	snippet := &Snippet{
		ID:    "snippet-1",
		Title: "Test Snippet",
		Code:  "package main\n\nfunc main() {}",
	}
	snippets[snippet.ID] = snippet

	tests := []struct {
		name           string
		snippetID      string
		expectedStatus int
		expectError    bool
	}{
		{
			name:           "Existing snippet",
			snippetID:      "snippet-1",
			expectedStatus: http.StatusOK,
			expectError:    false,
		},
		{
			name:           "Non-existent snippet",
			snippetID:      "snippet-999",
			expectedStatus: http.StatusNotFound,
			expectError:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/snippets/"+tt.snippetID, nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, w.Code)
			}

			var response APIResponse
			json.NewDecoder(w.Body).Decode(&response)

			hasError := response.Error != ""
			if hasError != tt.expectError {
				t.Errorf("Expected error: %v, got error: %v", tt.expectError, hasError)
			}
		})
	}
}

// TestDeleteSnippet tests deleting a snippet
func TestDeleteSnippet(t *testing.T) {
	resetSnippets()
	router := setupRouter()

	// Add test snippet
	snippet := &Snippet{
		ID:    "snippet-1",
		Title: "Test Snippet",
		Code:  "package main\n\nfunc main() {}",
	}
	snippets[snippet.ID] = snippet

	t.Run("Delete existing snippet", func(t *testing.T) {
		req := httptest.NewRequest("DELETE", "/snippets/snippet-1", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		// LEARNING: 204 No Content has no response body
		if w.Code != http.StatusNoContent {
			t.Errorf("Expected status 204, got %d", w.Code)
		}

		// Verify snippet was deleted
		if _, exists := snippets[snippet.ID]; exists {
			t.Error("Snippet should have been deleted")
		}
	})

	t.Run("Delete non-existent snippet", func(t *testing.T) {
		req := httptest.NewRequest("DELETE", "/snippets/snippet-999", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusNotFound {
			t.Errorf("Expected status 404, got %d", w.Code)
		}
	})
}

// LEARNING: Benchmark Tests
// Benchmark functions start with Benchmark and take *testing.B
// Run with: go test -bench=.
func BenchmarkHealthHandler(b *testing.B) {
	req := httptest.NewRequest("GET", "/health", nil)

	// LEARNING: b.N
	// The testing framework adjusts N to get reliable timing
	for i := 0; i < b.N; i++ {
		w := httptest.NewRecorder()
		healthHandler(w, req)
	}
}

// LEARNING: Running Tests
//
// Basic tests:
//   go test                    # Run all tests
//   go test -v                 # Verbose output
//   go test -run TestHealth    # Run specific test
//
// Coverage:
//   go test -cover             # Show coverage percentage
//   go test -coverprofile=coverage.out
//   go tool cover -html=coverage.out
//
// Benchmarks:
//   go test -bench=.           # Run all benchmarks
//   go test -bench=Health      # Run specific benchmark
//
// Tips:
// - Tests should be fast (mock external dependencies)
// - Tests should be independent (don't rely on order)
// - Use table-driven tests for multiple scenarios
// - Test both success and failure cases
// - Check edge cases (empty input, nil values, etc.)
