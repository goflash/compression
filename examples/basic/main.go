// Package basic demonstrates basic gzip compression usage with GoFlash middleware.
package main

import (
	"fmt"
	"net/http"
	"time"

	"github.com/goflash/compression"
	"github.com/goflash/flash/v2"
)

func main() {
	app := flash.New()

	// Basic gzip compression (default settings)
	app.Use(compression.Gzip())

	// Route with custom compression level
	app.GET("/api/data", func(c flash.Ctx) error {
		data := map[string]interface{}{
			"message":   "Hello from compressed API",
			"timestamp": time.Now(),
			"items":     []string{"item1", "item2", "item3"},
		}
		return c.JSON(data)
	}, compression.Gzip(compression.CompressionConfig{Level: 9})) // maximum compression

	// Route without compression
	app.GET("/api/uncompressed", func(c flash.Ctx) error {
		return c.String(http.StatusOK, "This response is not compressed")
	})

	// Static file serving with compression
	app.GET("/static/*filepath", func(c flash.Ctx) error {
		// Simulate serving a large file
		largeContent := generateLargeContent()
		return c.String(http.StatusOK, largeContent)
	}, compression.Gzip(compression.CompressionConfig{Level: 6})) // balanced compression

	fmt.Println("Server starting on :8080")
	fmt.Println("Test with:")
	fmt.Println("  curl -H 'Accept-Encoding: gzip' http://localhost:8080/api/data")
	fmt.Println("  curl -H 'Accept-Encoding: gzip' http://localhost:8080/static/large-file")
	fmt.Println("  curl http://localhost:8080/api/uncompressed")

	http.ListenAndServe(":8080", app)
}

func generateLargeContent() string {
	// Generate a large string to demonstrate compression
	content := "This is a large content that will benefit from compression. "
	for i := 0; i < 1000; i++ {
		content += "Repeating content to make it larger and show compression benefits. "
	}
	return content
}
