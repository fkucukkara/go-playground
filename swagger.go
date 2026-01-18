package main

import (
	"encoding/json"
	"net/http"
)

// Swagger/OpenAPI specification for CRUD-based Go Playground API
func swaggerHandler(w http.ResponseWriter, r *http.Request) {
	swagger := map[string]interface{}{
		"openapi": "3.0.0",
		"info": map[string]interface{}{
			"title":       "Go Playground API",
			"description": "Educational RESTful API for managing and executing Go code snippets. Demonstrates CRUD operations and REST best practices.",
			"version":     "1.0.0",
			"contact": map[string]interface{}{
				"name": "Go Playground API",
			},
		},
		"servers": []map[string]interface{}{
			{
				"url":         "http://localhost:8080",
				"description": "Local development server",
			},
		},
		"paths": map[string]interface{}{
			"/health": map[string]interface{}{
				"get": map[string]interface{}{
					"summary":     "Health check",
					"description": "Returns the health status of the API",
					"tags":        []string{"Health"},
					"responses": map[string]interface{}{
						"200": map[string]interface{}{
							"description": "API is healthy",
							"content": map[string]interface{}{
								"application/json": map[string]interface{}{
									"schema": map[string]interface{}{
										"$ref": "#/components/schemas/HealthResponse",
									},
								},
							},
						},
					},
				},
			},
			"/snippets": map[string]interface{}{
				"get": map[string]interface{}{
					"summary":     "List all snippets",
					"description": "Retrieves all Go code snippets",
					"tags":        []string{"Snippets"},
					"responses": map[string]interface{}{
						"200": map[string]interface{}{
							"description": "List of snippets",
							"content": map[string]interface{}{
								"application/json": map[string]interface{}{
									"schema": map[string]interface{}{
										"type": "object",
										"properties": map[string]interface{}{
											"success": map[string]interface{}{"type": "boolean"},
											"data": map[string]interface{}{
												"type": "object",
												"properties": map[string]interface{}{
													"snippets": map[string]interface{}{
														"type": "array",
														"items": map[string]interface{}{
															"$ref": "#/components/schemas/Snippet",
														},
													},
													"count": map[string]interface{}{"type": "integer"},
												},
											},
										},
									},
								},
							},
						},
					},
				},
				"post": map[string]interface{}{
					"summary":     "Create a new snippet",
					"description": "Creates a new Go code snippet",
					"tags":        []string{"Snippets"},
					"requestBody": map[string]interface{}{
						"required": true,
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"$ref": "#/components/schemas/CreateSnippetRequest",
								},
							},
						},
					},
					"responses": map[string]interface{}{
						"201": map[string]interface{}{
							"description": "Snippet created successfully",
							"headers": map[string]interface{}{
								"Location": map[string]interface{}{
									"description": "URL of the created snippet",
									"schema":      map[string]interface{}{"type": "string"},
								},
							},
							"content": map[string]interface{}{
								"application/json": map[string]interface{}{
									"schema": map[string]interface{}{
										"type": "object",
										"properties": map[string]interface{}{
											"success": map[string]interface{}{"type": "boolean"},
											"data": map[string]interface{}{
												"$ref": "#/components/schemas/Snippet",
											},
										},
									},
								},
							},
						},
						"400": map[string]interface{}{
							"description": "Invalid request",
							"content": map[string]interface{}{
								"application/json": map[string]interface{}{
									"schema": map[string]interface{}{
										"$ref": "#/components/schemas/ErrorResponse",
									},
								},
							},
						},
					},
				},
			},
			"/snippets/{id}": map[string]interface{}{
				"get": map[string]interface{}{
					"summary":     "Get a snippet",
					"description": "Retrieves a specific Go code snippet by ID",
					"tags":        []string{"Snippets"},
					"parameters": []map[string]interface{}{
						{
							"name":        "id",
							"in":          "path",
							"required":    true,
							"description": "Snippet ID",
							"schema":      map[string]interface{}{"type": "string"},
						},
					},
					"responses": map[string]interface{}{
						"200": map[string]interface{}{
							"description": "Snippet retrieved",
							"content": map[string]interface{}{
								"application/json": map[string]interface{}{
									"schema": map[string]interface{}{
										"type": "object",
										"properties": map[string]interface{}{
											"success": map[string]interface{}{"type": "boolean"},
											"data": map[string]interface{}{
												"$ref": "#/components/schemas/Snippet",
											},
										},
									},
								},
							},
						},
						"404": map[string]interface{}{
							"description": "Snippet not found",
							"content": map[string]interface{}{
								"application/json": map[string]interface{}{
									"schema": map[string]interface{}{
										"$ref": "#/components/schemas/ErrorResponse",
									},
								},
							},
						},
					},
				},
				"put": map[string]interface{}{
					"summary":     "Update a snippet",
					"description": "Updates an existing Go code snippet",
					"tags":        []string{"Snippets"},
					"parameters": []map[string]interface{}{
						{
							"name":        "id",
							"in":          "path",
							"required":    true,
							"description": "Snippet ID",
							"schema":      map[string]interface{}{"type": "string"},
						},
					},
					"requestBody": map[string]interface{}{
						"required": true,
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"$ref": "#/components/schemas/UpdateSnippetRequest",
								},
							},
						},
					},
					"responses": map[string]interface{}{
						"200": map[string]interface{}{
							"description": "Snippet updated",
							"content": map[string]interface{}{
								"application/json": map[string]interface{}{
									"schema": map[string]interface{}{
										"type": "object",
										"properties": map[string]interface{}{
											"success": map[string]interface{}{"type": "boolean"},
											"data": map[string]interface{}{
												"$ref": "#/components/schemas/Snippet",
											},
										},
									},
								},
							},
						},
						"400": map[string]interface{}{
							"description": "Invalid request",
							"content": map[string]interface{}{
								"application/json": map[string]interface{}{
									"schema": map[string]interface{}{
										"$ref": "#/components/schemas/ErrorResponse",
									},
								},
							},
						},
						"404": map[string]interface{}{
							"description": "Snippet not found",
							"content": map[string]interface{}{
								"application/json": map[string]interface{}{
									"schema": map[string]interface{}{
										"$ref": "#/components/schemas/ErrorResponse",
									},
								},
							},
						},
					},
				},
				"delete": map[string]interface{}{
					"summary":     "Delete a snippet",
					"description": "Deletes a Go code snippet",
					"tags":        []string{"Snippets"},
					"parameters": []map[string]interface{}{
						{
							"name":        "id",
							"in":          "path",
							"required":    true,
							"description": "Snippet ID",
							"schema":      map[string]interface{}{"type": "string"},
						},
					},
					"responses": map[string]interface{}{
						"204": map[string]interface{}{
							"description": "Snippet deleted successfully",
						},
						"404": map[string]interface{}{
							"description": "Snippet not found",
							"content": map[string]interface{}{
								"application/json": map[string]interface{}{
									"schema": map[string]interface{}{
										"$ref": "#/components/schemas/ErrorResponse",
									},
								},
							},
						},
					},
				},
			},
			"/snippets/{id}/execute": map[string]interface{}{
				"post": map[string]interface{}{
					"summary":     "Execute a snippet",
					"description": "Compiles and executes a Go code snippet",
					"tags":        []string{"Execution"},
					"parameters": []map[string]interface{}{
						{
							"name":        "id",
							"in":          "path",
							"required":    true,
							"description": "Snippet ID",
							"schema":      map[string]interface{}{"type": "string"},
						},
					},
					"requestBody": map[string]interface{}{
						"required": false,
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type": "object",
									"properties": map[string]interface{}{
										"timeout": map[string]interface{}{
											"type":        "integer",
											"description": "Execution timeout in seconds (max 5)",
											"minimum":     1,
											"maximum":     5,
										},
									},
								},
							},
						},
					},
					"responses": map[string]interface{}{
						"200": map[string]interface{}{
							"description": "Execution result",
							"content": map[string]interface{}{
								"application/json": map[string]interface{}{
									"schema": map[string]interface{}{
										"type": "object",
										"properties": map[string]interface{}{
											"success": map[string]interface{}{"type": "boolean"},
											"data": map[string]interface{}{
												"$ref": "#/components/schemas/ExecuteResponse",
											},
										},
									},
								},
							},
						},
						"404": map[string]interface{}{
							"description": "Snippet not found",
							"content": map[string]interface{}{
								"application/json": map[string]interface{}{
									"schema": map[string]interface{}{
										"$ref": "#/components/schemas/ErrorResponse",
									},
								},
							},
						},
					},
				},
			},
		},
		"components": map[string]interface{}{
			"schemas": map[string]interface{}{
				"Snippet": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"id":          map[string]interface{}{"type": "string", "example": "snippet-1"},
						"title":       map[string]interface{}{"type": "string", "example": "Hello World"},
						"code":        map[string]interface{}{"type": "string", "example": "package main\\n\\nimport \"fmt\"\\n\\nfunc main() {\\n\\tfmt.Println(\"Hello, World!\")\\n}"},
						"description": map[string]interface{}{"type": "string", "example": "Classic Hello World program"},
						"createdAt":   map[string]interface{}{"type": "string", "format": "date-time"},
						"updatedAt":   map[string]interface{}{"type": "string", "format": "date-time"},
					},
				},
				"CreateSnippetRequest": map[string]interface{}{
					"type":     "object",
					"required": []string{"title", "code"},
					"properties": map[string]interface{}{
						"title":       map[string]interface{}{"type": "string", "example": "Hello World"},
						"code":        map[string]interface{}{"type": "string", "example": "package main\\n\\nimport \"fmt\"\\n\\nfunc main() {\\n\\tfmt.Println(\"Hello, World!\")\\n}"},
						"description": map[string]interface{}{"type": "string", "example": "Classic Hello World program"},
					},
				},
				"UpdateSnippetRequest": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"title":       map[string]interface{}{"type": "string"},
						"code":        map[string]interface{}{"type": "string"},
						"description": map[string]interface{}{"type": "string"},
					},
				},
				"ExecuteResponse": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"output":        map[string]interface{}{"type": "string", "example": "Hello, World!\\n"},
						"errors":        map[string]interface{}{"type": "string", "example": ""},
						"executionTime": map[string]interface{}{"type": "integer", "example": 150, "description": "Execution time in milliseconds"},
					},
				},
				"HealthResponse": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"success": map[string]interface{}{"type": "boolean"},
						"data": map[string]interface{}{
							"type": "object",
							"properties": map[string]interface{}{
								"status":    map[string]interface{}{"type": "string", "example": "healthy"},
								"timestamp": map[string]interface{}{"type": "string", "format": "date-time"},
								"version":   map[string]interface{}{"type": "string", "example": "1.0.0"},
							},
						},
					},
				},
				"ErrorResponse": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"success": map[string]interface{}{"type": "boolean", "example": false},
						"error":   map[string]interface{}{"type": "string", "example": "Snippet not found"},
					},
				},
			},
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(swagger)
}
