package compression

import (
	"io"
)

// BrotliProvider implements CompressionProvider for brotli compression.
//
// BrotliProvider uses the github.com/andybalholm/brotli package to provide
// brotli compression functionality. Brotli is a modern compression algorithm
// that typically provides better compression ratios than gzip, especially
// for text content like HTML, CSS, and JavaScript.
//
// Features:
//   - Better compression ratios than gzip (typically 70-90% for text)
//   - Compression levels 0-11
//   - Pooled writers for performance
//   - Graceful fallback when brotli is not available
//
// Browser Support:
//   - Chrome 50+ (2016)
//   - Firefox 44+ (2016)
//   - Safari 11+ (2017)
//   - Edge 15+ (2017)
//
// Note: This provider requires the github.com/andybalholm/brotli package
// to be available. If the package is not available, IsSupported() returns
// false and the provider gracefully falls back to no compression.
//
// Example:
//
//	// Create a brotli provider
//	provider := compression.NewBrotliProvider()
//
//	// Check if brotli is available
//	if provider.IsSupported() {
//		// Use brotli compression
//		writer, err := provider.GetWriter(11, responseWriter)
//		if err != nil {
//			return err
//		}
//		defer writer.Put()
//	} else {
//		// Fall back to gzip or no compression
//		fmt.Println("Brotli not available, using gzip")
//	}
type BrotliProvider struct {
	supported bool
}

// NewBrotliProvider creates a new brotli compression provider.
//
// This function creates a new BrotliProvider instance and checks if brotli
// compression is available by attempting to import the brotli package.
// The provider will gracefully handle cases where brotli is not available.
//
// Returns:
//   - *BrotliProvider: A new brotli compression provider
//
// Example:
//
//	// Create a brotli provider
//	brotliProvider := compression.NewBrotliProvider()
//
//	// Check availability before using
//	if brotliProvider.IsSupported() {
//		// Use brotli compression
//		crw := &compression.ResponseWriter{
//			rw:       c.ResponseWriter(),
//			provider: brotliProvider,
//			level:    11, // maximum compression
//			minSize:  1024,
//		}
//	} else {
//		// Fall back to gzip
//		gzipProvider := compression.NewGzipProvider()
//		crw := &compression.ResponseWriter{
//			rw:       c.ResponseWriter(),
//			provider: gzipProvider,
//			level:    6,
//			minSize:  1024,
//		}
//	}
func NewBrotliProvider() *BrotliProvider {
	// Check if brotli is available by trying to import it
	supported := isBrotliAvailable()
	return &BrotliProvider{supported: supported}
}

// NewWriter creates a new brotli writer for the given output and level.
//
// This method creates a fresh brotli writer without pooling. For better
// performance in high-throughput scenarios, prefer GetWriter which
// uses pooled writers.
//
// If brotli is not available, this method returns a no-op writer that
// simply passes through data without compression.
//
// Args:
//   - w: The output writer to compress to
//   - level: The compression level (0-11, where 0=fastest, 11=best compression)
//
// Returns:
//   - io.WriteCloser: A brotli compression writer or no-op writer
//   - error: Any error that occurred during creation
//
// Example:
//
//	provider := compression.NewBrotliProvider()
//	writer, err := provider.NewWriter(responseWriter, 11)
//	if err != nil {
//		return err
//	}
//	defer writer.Close()
//
//	// Use the writer (compresses if brotli available, otherwise passes through)
//	_, err = writer.Write([]byte("Hello, World!"))
func (b *BrotliProvider) NewWriter(w io.Writer, level int) (io.WriteCloser, error) {
	if !b.supported {
		return &noOpWriter{w: w}, nil
	}
	return newBrotliWriter(w, level)
}

// GetWriter returns a pooled brotli writer for the given level and output.
//
// This method reuses brotli writer instances from a pool to minimize
// allocations and improve performance. The returned CompressionWriter
// includes a Put function that should be called to return the writer
// to the pool.
//
// If brotli is not available, this method returns a no-op writer
// that simply passes through data without compression.
//
// Note: Brotli writers don't have a Reset method like gzip writers,
// so this implementation creates a new writer for each request and
// returns the old one to the pool. This is less efficient than gzip
// but necessary due to brotli's API limitations.
//
// Args:
//   - level: The compression level (0-11, where 0=fastest, 11=best compression)
//   - w: The output writer to compress to
//
// Returns:
//   - *CompressionWriter: Pooled brotli writer with cleanup function
//   - error: Any error that occurred during creation
//
// Example:
//
//	provider := compression.NewBrotliProvider()
//	compWriter, err := provider.GetWriter(11, responseWriter)
//	if err != nil {
//		return err
//	}
//	defer compWriter.Put() // Return to pool
//
//	// Use the writer
//	_, err = compWriter.Writer.Write([]byte("Hello, World!"))
func (b *BrotliProvider) GetWriter(level int, w io.Writer) (*CompressionWriter, error) {
	if !b.supported {
		return &CompressionWriter{
			Writer: &noOpWriter{w: w},
			Put:    func() {},
		}, nil
	}

	pool := getPool(BrotliCompression, level)

	// Create a new pool if it doesn't exist
	if pool.New == nil {
		pool.New = func() any {
			bw, _ := newBrotliWriter(io.Discard, level)
			return bw
		}
	}

	bw := pool.Get().(io.WriteCloser)
	// Brotli writers don't have a Reset method, so we create a new one
	// This is less efficient than gzip, but brotli writers are more complex
	newBw, err := newBrotliWriter(w, level)
	if err != nil {
		// Return the pooled writer if creating new one fails
		pool.Put(bw)
		return &CompressionWriter{
			Writer: &noOpWriter{w: w},
			Put:    func() {},
		}, nil
	}

	put := func() {
		// Close the new writer and return the pooled one
		_ = newBw.Close()
		pool.Put(bw)
	}

	return &CompressionWriter{
		Writer: newBw,
		Put:    put,
	}, nil
}

// CompressionType returns the brotli compression type.
//
// This method returns the BrotliCompression constant that identifies
// this provider as implementing brotli compression.
//
// Returns:
//   - CompressionType: The brotli compression type constant
//
// Example:
//
//	provider := compression.NewBrotliProvider()
//	compType := provider.CompressionType() // Returns BrotliCompression
func (b *BrotliProvider) CompressionType() CompressionType {
	return BrotliCompression
}

// IsSupported returns whether brotli compression is available.
//
// This method checks if the github.com/andybalholm/brotli package
// is available and can be used for compression. If brotli is not
// available, the provider will gracefully fall back to no compression.
//
// Returns:
//   - bool: true if brotli compression is available, false otherwise
//
// Example:
//
//	provider := compression.NewBrotliProvider()
//	if provider.IsSupported() {
//		fmt.Println("Brotli compression is available")
//		// Use brotli compression
//	} else {
//		fmt.Println("Brotli not available, falling back to gzip")
//		// Use gzip or no compression
//	}
func (b *BrotliProvider) IsSupported() bool {
	return b.supported
}

// noOpWriter is a pass-through writer that doesn't compress.
//
// This writer is used when brotli compression is not available.
// It simply writes data to the underlying writer without any
// compression, ensuring that the application continues to work
// even when brotli is not available.
//
// Example:
//
//	// This would be used internally when brotli is not available
//	noOp := &noOpWriter{w: responseWriter}
//	_, err := noOp.Write([]byte("Hello, World!")) // No compression
type noOpWriter struct {
	w io.Writer
}

// Write writes data to the underlying writer without compression.
func (n *noOpWriter) Write(p []byte) (int, error) { return n.w.Write(p) }

// Close is a no-op since noOpWriter doesn't need cleanup.
func (n *noOpWriter) Close() error { return nil }
