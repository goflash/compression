package compression

import (
	"compress/gzip"
	"io"
)

// GzipProvider implements CompressionProvider for gzip compression.
//
// GzipProvider uses the Go standard library's compress/gzip package to provide
// gzip compression functionality. It's always available and provides good
// compression ratios with reasonable CPU usage.
//
// Features:
//   - Always supported (uses Go stdlib)
//   - Compression levels 1-9
//   - Pooled writers for performance
//   - Automatic writer reset and cleanup
//
// Example:
//
//	// Create a gzip provider
//	provider := compression.NewGzipProvider()
//
//	// Check if supported (always true for gzip)
//	if provider.IsSupported() {
//		// Use the provider
//		writer, err := provider.GetWriter(6, responseWriter)
//		if err != nil {
//			return err
//		}
//		defer writer.Put()
//	}
type GzipProvider struct{}

// NewGzipProvider creates a new gzip compression provider.
//
// This function creates a new GzipProvider instance that can be used
// to create gzip compression writers. Since gzip is part of the Go
// standard library, this provider is always available.
//
// Returns:
//   - *GzipProvider: A new gzip compression provider
//
// Example:
//
//	// Create a gzip provider
//	gzipProvider := compression.NewGzipProvider()
//
//	// Use it in middleware
//	crw := &compression.ResponseWriter{
//		rw:       c.ResponseWriter(),
//		provider: gzipProvider,
//		level:    6,
//		minSize:  1024,
//	}
func NewGzipProvider() *GzipProvider {
	return &GzipProvider{}
}

// NewWriter creates a new gzip writer for the given output and level.
//
// This method creates a fresh gzip.Writer without pooling. For better
// performance in high-throughput scenarios, prefer GetWriter which
// uses pooled writers.
//
// Args:
//   - w: The output writer to compress to
//   - level: The compression level (1-9, where 1=fastest, 9=best compression)
//
// Returns:
//   - io.WriteCloser: A gzip compression writer
//   - error: Any error that occurred during creation
//
// Example:
//
//	provider := compression.NewGzipProvider()
//	writer, err := provider.NewWriter(responseWriter, 6)
//	if err != nil {
//		return err
//	}
//	defer writer.Close()
//
//	// Use the writer
//	_, err = writer.Write([]byte("Hello, World!"))
func (g *GzipProvider) NewWriter(w io.Writer, level int) (io.WriteCloser, error) {
	return gzip.NewWriterLevel(w, level)
}

// GetWriter returns a pooled gzip writer for the given level and output.
//
// This method reuses gzip.Writer instances from a pool to minimize
// allocations and improve performance. The returned CompressionWriter
// includes a Put function that should be called to return the writer
// to the pool.
//
// The pooled writer is automatically reset to the new output writer
// and configured with the specified compression level.
//
// Args:
//   - level: The compression level (1-9, where 1=fastest, 9=best compression)
//   - w: The output writer to compress to
//
// Returns:
//   - *CompressionWriter: Pooled gzip writer with cleanup function
//   - error: Any error that occurred during creation
//
// Example:
//
//	provider := compression.NewGzipProvider()
//	compWriter, err := provider.GetWriter(6, responseWriter)
//	if err != nil {
//		return err
//	}
//	defer compWriter.Put() // Return to pool
//
//	// Use the writer
//	_, err = compWriter.Writer.Write([]byte("Hello, World!"))
func (g *GzipProvider) GetWriter(level int, w io.Writer) (*CompressionWriter, error) {
	pool := getPool(GzipCompression, level)

	// Create a new pool if it doesn't exist
	if pool.New == nil {
		pool.New = func() any {
			gw, _ := gzip.NewWriterLevel(io.Discard, level)
			return gw
		}
	}

	gw := pool.Get().(*gzip.Writer)
	gw.Reset(w)

	put := func() {
		// Always close and reset before putting back to pool
		_ = gw.Close()
		gw.Reset(io.Discard)
		pool.Put(gw)
	}

	return &CompressionWriter{
		Writer: gw,
		Put:    put,
	}, nil
}

// CompressionType returns the gzip compression type.
//
// This method returns the GzipCompression constant that identifies
// this provider as implementing gzip compression.
//
// Returns:
//   - CompressionType: The gzip compression type constant
//
// Example:
//
//	provider := compression.NewGzipProvider()
//	compType := provider.CompressionType() // Returns GzipCompression
func (g *GzipProvider) CompressionType() CompressionType {
	return GzipCompression
}

// IsSupported returns true as gzip is always supported via stdlib.
//
// Since gzip compression is provided by the Go standard library's
// compress/gzip package, it's always available and supported.
//
// Returns:
//   - bool: Always returns true
//
// Example:
//
//	provider := compression.NewGzipProvider()
//	if provider.IsSupported() {
//		// This will always be true for gzip
//		fmt.Println("Gzip compression is supported")
//	}
func (g *GzipProvider) IsSupported() bool {
	return true
}
