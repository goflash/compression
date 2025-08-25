package compression

import (
	"net/http"
	"strings"

	"github.com/goflash/flash/v2"
)

// UnifiedConfig configures the unified compression middleware.
//
// UnifiedConfig allows you to configure multiple compression types with
// automatic fallback based on client support. The middleware will use
// the first compression type from the Types list that the client supports.
//
// Features:
//   - Multiple compression type support (gzip, brotli)
//   - Automatic fallback based on client Accept-Encoding
//   - Configurable compression levels and minimum size thresholds
//   - Graceful handling of unsupported compression types
//
// Example:
//
//	// Basic unified compression with gzip fallback
//	app.Use(compression.Compress(compression.UnifiedConfig{
//		Types: []compression.CompressionType{
//			compression.BrotliCompression,
//			compression.GzipCompression,
//		},
//		Level: 6,
//		MinSize: 1024,
//	}))
//
//	// Route-specific unified compression
//	app.GET("/api/data", handler, compression.Compress(compression.UnifiedConfig{
//		Types: []compression.CompressionType{compression.GzipCompression},
//		Level: 9, // maximum compression
//		MinSize: 512,
//	}))
type UnifiedConfig struct {
	// Types specifies the compression types to use, in order of preference.
	//
	// The middleware will use the first type that the client supports
	// via the Accept-Encoding header. If none are supported, no
	// compression is applied.
	//
	// Common patterns:
	//   - [BrotliCompression, GzipCompression]: Prefer brotli, fallback to gzip
	//   - [GzipCompression]: Gzip only (widest compatibility)
	//   - [BrotliCompression]: Brotli only (best compression, modern browsers)
	//
	// Default: [GzipCompression] (widest compatibility)
	Types []CompressionType

	// Level sets the compression level.
	//
	// For gzip: 1-9 (higher = better compression but slower)
	// For brotli: 0-11 (higher = better compression but slower)
	//
	// Recommended levels:
	//   - 1-3: Fast compression, good for dynamic content
	//   - 4-6: Balanced performance (default)
	//   - 7-9: High compression, good for static assets
	//   - 10-11: Maximum compression (brotli only)
	//
	// Default: 6 (balanced performance)
	Level int

	// MinSize sets the minimum response size to compress (in bytes).
	//
	// Responses smaller than this threshold are not compressed to avoid
	// the overhead of compression setup and headers. This is especially
	// important for small API responses where compression overhead
	// might exceed the benefits.
	//
	// Recommended thresholds:
	//   - 0: Compress all responses (may be inefficient for small responses)
	//   - 256: Compress small text files (CSS, JS)
	//   - 512: Compress small API responses
	//   - 1024: General purpose (default)
	//   - 2048: Only compress larger responses
	//
	// Default: 0 (compress all responses)
	MinSize int
}

// DefaultUnifiedConfig returns a safe default configuration for unified compression.
//
// The default configuration provides good compression with reasonable performance:
//   - Gzip compression (widest browser support)
//   - Level 6 (balanced compression/performance)
//   - 0 minimum size (compress all responses)
//
// This configuration ensures maximum compatibility while providing
// good compression ratios for most content types.
//
// Returns:
//   - UnifiedConfig: A safe default configuration
//
// Example:
//
//	// Use default configuration
//	app.Use(compression.Compress())
//
//	// Customize from defaults
//	config := compression.DefaultUnifiedConfig()
//	config.Types = []compression.CompressionType{
//		compression.BrotliCompression,
//		compression.GzipCompression,
//	}
//	config.Level = 9
//	app.Use(compression.Compress(config))
func DefaultUnifiedConfig() UnifiedConfig {
	return UnifiedConfig{
		Types:   []CompressionType{GzipCompression},
		Level:   6,
		MinSize: 0,
	}
}

// Compress returns middleware that enables compression when the client supports it.
//
// This middleware provides unified compression support for HTTP responses.
// It can handle multiple compression types and automatically selects the best
// available compression based on client support and server capabilities.
//
// Behavior:
//   - Checks Accept-Encoding header for supported compression types
//   - Uses the first supported type from the Types list
//   - Skips compression for HEAD requests and certain status codes
//   - Skips compression for responses smaller than MinSize
//   - Respects existing Content-Encoding headers
//   - Sets appropriate Content-Encoding and Vary headers
//
// Performance notes:
//   - Uses pooled compression writers to minimize allocations
//   - Lazy initialization: compression writer created only on first Write
//   - Automatic cleanup via defer in middleware
//
// Security considerations:
//   - Only compresses when client explicitly requests supported encoding
//   - Respects existing Content-Encoding headers
//   - Does not compress responses that are already encoded
//
// Args:
//   - cfgs: Optional configuration. If not provided, uses DefaultUnifiedConfig()
//
// Returns:
//   - flash.Middleware: Compression middleware function
//
// Example:
//
//	// Default gzip compression
//	app.Use(compression.Compress())
//
//	// Prefer brotli, fallback to gzip
//	app.Use(compression.Compress(compression.UnifiedConfig{
//		Types: []compression.CompressionType{
//			compression.BrotliCompression,
//			compression.GzipCompression,
//		},
//		Level: 9, // maximum compression
//	}))
//
//	// Route-specific compression
//	app.GET("/api/data", handler, compression.Compress(compression.UnifiedConfig{
//		Types: []compression.CompressionType{compression.GzipCompression},
//		Level: 6,
//		MinSize: 512, // compress smaller responses for API
//	}))
//
//	// High compression for static assets
//	app.GET("/static/*", staticHandler, compression.Compress(compression.UnifiedConfig{
//		Types: []compression.CompressionType{
//			compression.BrotliCompression,
//			compression.GzipCompression,
//		},
//		Level: 9,    // maximum compression
//		MinSize: 256, // compress even small files
//	}))
func Compress(cfgs ...UnifiedConfig) flash.Middleware {
	cfg := DefaultUnifiedConfig()
	if len(cfgs) > 0 {
		c := cfgs[0]
		if len(c.Types) > 0 {
			cfg.Types = c.Types
		}
		if c.Level != 0 {
			// Validate compression level (0-11 to support both gzip and brotli ranges)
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

	// Create providers for each compression type
	providers := make(map[CompressionType]CompressionProvider)
	providers[GzipCompression] = NewGzipProvider()
	providers[BrotliCompression] = NewBrotliProvider()

	return func(next flash.Handler) flash.Handler {
		return func(c flash.Ctx) error {
			r := c.Request()
			if c.Method() == http.MethodHead {
				return next(c)
			}

			// Find the first supported compression type
			acceptEncoding := r.Header.Get("Accept-Encoding")
			var selectedProvider CompressionProvider
			for _, compType := range cfg.Types {
				if strings.Contains(acceptEncoding, string(compType)) {
					provider := providers[compType]
					if provider != nil && provider.IsSupported() {
						selectedProvider = provider
						break
					}
				}
			}

			if selectedProvider == nil {
				return next(c)
			}

			crw := &ResponseWriter{
				rw:       c.ResponseWriter(),
				provider: selectedProvider,
				level:    cfg.Level,
				minSize:  cfg.MinSize,
			}
			c.SetResponseWriter(crw)
			defer crw.Close()

			return next(c)
		}
	}
}
