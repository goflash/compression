package compression

import (
	"net/http"
	"strings"

	"github.com/goflash/flash/v2"
)

// Gzip returns middleware that enables gzip compression when the client sends Accept-Encoding: gzip.
//
// This middleware provides gzip compression for HTTP responses when the client
// supports it via the Accept-Encoding header. It uses pooled gzip.Writer instances
// to minimize allocations and GC pressure.
//
// Behavior:
//   - Checks Accept-Encoding header for "gzip" support
//   - Skips compression for HEAD requests (no body to compress)
//   - Skips compression for 204 No Content and 304 Not Modified responses
//   - Respects existing Content-Encoding headers (doesn't double-compress)
//   - Sets Content-Encoding: gzip and Vary: Accept-Encoding headers
//   - Removes Content-Length header when compressing (chunked transfer)
//
// Performance notes:
//   - Uses pooled gzip writers to minimize allocations
//   - Lazy initialization: gzip writer created only on first Write
//   - Automatic cleanup via defer in middleware
//
// Security considerations:
//   - Only compresses when client explicitly requests gzip
//   - Respects existing Content-Encoding headers
//   - Does not compress responses that are already encoded
//
// Args:
//   - cfgs: Optional configuration. If not provided, uses default settings
//
// Returns:
//   - flash.Middleware: Gzip compression middleware function
//
// Example:
//
//	// Global gzip compression
//	app.Use(compression.Gzip())
//
//	// Route-specific compression with custom level
//	app.GET("/api/data", handler, compression.Gzip(compression.CompressionConfig{Level: 9}))
//
//	// Multiple compression levels for different routes
//	app.Use(compression.Gzip(compression.CompressionConfig{Level: 6})) // global
//	app.GET("/static/*", staticHandler, compression.Gzip(compression.CompressionConfig{Level: 9})) // high compression for static files
//
//	// Custom minimum size threshold
//	app.GET("/api/small", handler, compression.Gzip(compression.CompressionConfig{
//		Level: 6,
//		MinSize: 2048, // only compress responses > 2KB
//	}))
func Gzip(cfgs ...CompressionConfig) flash.Middleware {
	cfg := CompressionConfig{Level: 6, MinSize: 0}
	if len(cfgs) > 0 {
		c := cfgs[0]
		if c.Level != 0 {
			// Validate gzip compression level (1-9)
			if c.Level < 1 || c.Level > 9 {
				cfg.Level = 6 // Use default for invalid levels
			} else {
				cfg.Level = c.Level
			}
		}
		if c.MinSize >= 0 { // Allow 0 as a valid MinSize
			cfg.MinSize = c.MinSize
		}
	}

	provider := NewGzipProvider()

	return func(next flash.Handler) flash.Handler {
		return func(c flash.Ctx) error {
			r := c.Request()
			if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") || c.Method() == http.MethodHead {
				return next(c)
			}

			crw := &ResponseWriter{
				rw:       c.ResponseWriter(),
				provider: provider,
				level:    cfg.Level,
				minSize:  cfg.MinSize,
			}
			c.SetResponseWriter(crw)
			defer crw.Close()

			return next(c)
		}
	}
}

// Brotli returns middleware that enables brotli compression when the client sends Accept-Encoding: br.
//
// This middleware provides brotli compression for HTTP responses when the client
// supports it via the Accept-Encoding header. Brotli typically provides better
// compression ratios than gzip, especially for text content.
//
// Behavior:
//   - Checks Accept-Encoding header for "br" support
//   - Skips compression for HEAD requests (no body to compress)
//   - Skips compression for 204 No Content and 304 Not Modified responses
//   - Respects existing Content-Encoding headers (doesn't double-compress)
//   - Sets Content-Encoding: br and Vary: Accept-Encoding headers
//   - Removes Content-Length header when compressing (chunked transfer)
//   - Gracefully falls back to no compression if brotli is not available
//
// Performance notes:
//   - Uses pooled brotli writers to minimize allocations
//   - Lazy initialization: brotli writer created only on first Write
//   - Automatic cleanup via defer in middleware
//
// Security considerations:
//   - Only compresses when client explicitly requests brotli
//   - Respects existing Content-Encoding headers
//   - Does not compress responses that are already encoded
//
// Browser Support:
//   - Chrome 50+ (2016)
//   - Firefox 44+ (2016)
//   - Safari 11+ (2017)
//   - Edge 15+ (2017)
//
// Args:
//   - cfgs: Optional configuration. If not provided, uses default settings
//
// Returns:
//   - flash.Middleware: Brotli compression middleware function
//
// Example:
//
//	// Global brotli compression (if available)
//	app.Use(compression.Brotli())
//
//	// Route-specific compression with custom level
//	app.GET("/api/data", handler, compression.Brotli(compression.CompressionConfig{Level: 11}))
//
//	// High compression for static assets
//	app.GET("/static/*", staticHandler, compression.Brotli(compression.CompressionConfig{
//		Level: 11,   // maximum compression
//		MinSize: 256, // compress even small files
//	}))
//
//	// Fallback to gzip if brotli is not available
//	app.Use(compression.Compress(compression.UnifiedConfig{
//		Types: []compression.CompressionType{
//			compression.BrotliCompression,
//			compression.GzipCompression,
//		},
//		Level: 6,
//	}))
func Brotli(cfgs ...CompressionConfig) flash.Middleware {
	cfg := CompressionConfig{Level: 6, MinSize: 0}
	if len(cfgs) > 0 {
		c := cfgs[0]
		if c.Level != 0 {
			// Validate brotli compression level (0-11)
			if c.Level < 0 || c.Level > 11 {
				cfg.Level = 6 // Use default for invalid levels
			} else {
				cfg.Level = c.Level
			}
		}
		if c.MinSize >= 0 { // Allow 0 as a valid MinSize
			cfg.MinSize = c.MinSize
		}
	}

	provider := NewBrotliProvider()

	return func(next flash.Handler) flash.Handler {
		return func(c flash.Ctx) error {
			r := c.Request()
			if !strings.Contains(r.Header.Get("Accept-Encoding"), "br") || c.Method() == http.MethodHead {
				return next(c)
			}

			// If brotli is not supported, skip compression
			if !provider.IsSupported() {
				return next(c)
			}

			crw := &ResponseWriter{
				rw:       c.ResponseWriter(),
				provider: provider,
				level:    cfg.Level,
				minSize:  cfg.MinSize,
			}
			c.SetResponseWriter(crw)
			defer crw.Close()

			return next(c)
		}
	}
}
