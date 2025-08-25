package main

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"github.com/goflash/compression"
	"github.com/goflash/flash/v2"
)

func main() {
	app := flash.New()

	// Global compression with brotli preference, gzip fallback
	app.Use(compression.Compress(compression.UnifiedConfig{
		Types: []compression.CompressionType{
			compression.BrotliCompression, // Prefer brotli (when available)
			compression.GzipCompression,   // Fallback to gzip
		},
		Level:   6,
		MinSize: 1024, // Only compress responses > 1KB
	}))

	// API endpoint with JSON compression
	app.GET("/api/info", func(c flash.Ctx) error {
		info := map[string]interface{}{
			"name":        "GoFlash Compression Demo",
			"description": "Static file serving with compression",
			"features":    []string{"gzip", "brotli", "unified compression"},
			"endpoints":   []string{"/api/info", "/files/*", "/gzip-only", "/brotli-only"},
		}
		return c.JSON(info)
	})

	// Route with maximum compression for large responses
	app.GET("/api/large", func(c flash.Ctx) error {
		// Generate a large response to demonstrate compression
		largeData := generateLargeData()
		return c.JSON(largeData)
	}, compression.Compress(compression.UnifiedConfig{
		Types:   []compression.CompressionType{compression.GzipCompression},
		Level:   9,   // Maximum compression
		MinSize: 512, // Lower threshold for this route
	}))

	// Static file serving with compression
	// This serves Go files from the current directory
	app.Static("/files", ".")

	// Custom handler for Go files with compression
	app.GET("/go-files/*filepath", func(c flash.Ctx) error {
		filePath := c.Param("filepath")

		// Security: only serve .go files
		if filepath.Ext(filePath) != ".go" {
			return c.String(http.StatusForbidden, "Only .go files are allowed")
		}

		// Read and serve the file content
		content, err := os.ReadFile(os.Getenv("PWD") + "/" + filePath)
		if err != nil {
			return c.String(http.StatusNotFound, "File not found")
		}

		// Set appropriate content type
		c.ResponseWriter().Header().Set("Content-Type", "text/plain; charset=utf-8")
		return c.String(http.StatusOK, string(content))
	}, compression.Compress(compression.UnifiedConfig{
		Types:   []compression.CompressionType{compression.GzipCompression},
		Level:   6,
		MinSize: 256, // Compress even small Go files
	}))

	// Individual compression middleware examples
	app.GET("/gzip-only", func(c flash.Ctx) error {
		return c.String(http.StatusOK, "This response uses gzip compression only")
	}, compression.Gzip(compression.CompressionConfig{Level: 6}))

	app.GET("/brotli-only", func(c flash.Ctx) error {
		return c.String(http.StatusOK, "This response uses brotli compression only")
	}, compression.Brotli(compression.CompressionConfig{Level: 11}))

	// Small response that won't be compressed due to MinSize
	app.GET("/small", func(c flash.Ctx) error {
		return c.String(http.StatusOK, "This is a small response")
	})

	fmt.Println("Advanced Compression Server starting on :8080")
	fmt.Println()
	fmt.Println("Test endpoints:")
	fmt.Println("  # API with JSON compression")
	fmt.Println("  curl -H 'Accept-Encoding: gzip' http://localhost:8080/api/info")
	fmt.Println("  curl -H 'Accept-Encoding: br' http://localhost:8080/api/info")
	fmt.Println()
	fmt.Println("  # Large response with maximum compression")
	fmt.Println("  curl -H 'Accept-Encoding: gzip' http://localhost:8080/api/large")
	fmt.Println()
	fmt.Println("  # Static file serving (Go files)")
	fmt.Println("  curl -H 'Accept-Encoding: gzip' http://localhost:8080/go-files/main.go")
	fmt.Println()
	fmt.Println("  # Individual compression middlewares")
	fmt.Println("  curl -H 'Accept-Encoding: gzip' http://localhost:8080/gzip-only")
	fmt.Println("  curl -H 'Accept-Encoding: br' http://localhost:8080/brotli-only")
	fmt.Println()
	fmt.Println("  # Small response (no compression)")
	fmt.Println("  curl -H 'Accept-Encoding: gzip' http://localhost:8080/small")
	fmt.Println()
	fmt.Println("  # Test fallback behavior")
	fmt.Println("  curl -H 'Accept-Encoding: br, gzip' http://localhost:8080/api/info")

	http.ListenAndServe(":8080", app)
}

func generateLargeData() map[string]interface{} {
	// Generate a large dataset to demonstrate compression
	items := make([]map[string]interface{}, 50)
	for i := 0; i < 50; i++ {
		items[i] = map[string]interface{}{
			"id":    i,
			"name":  fmt.Sprintf("Item %d", i),
			"value": fmt.Sprintf("Value for item %d with some additional text to make it larger", i),
			"tags":  []string{"tag1", "tag2", "tag3"},
			"meta": map[string]interface{}{
				"created": "2024-01-01T00:00:00Z",
				"updated": "2024-01-01T00:00:00Z",
				"status":  "active",
			},
		}
	}

	return map[string]interface{}{
		"message":   "Large dataset for compression demonstration",
		"count":     len(items),
		"items":     items,
		"timestamp": "2024-01-01T00:00:00Z",
		"version":   "1.0.0",
		"compression": map[string]interface{}{
			"enabled": true,
			"type":    "gzip",
			"level":   9,
		},
	}
}
