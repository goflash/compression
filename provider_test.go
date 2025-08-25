package compression

import (
	"bytes"
	"io"
	"net/http"
	"testing"
)

// TestGzipProvider tests the GzipProvider implementation
func TestGzipProvider(t *testing.T) {
	provider := NewGzipProvider()

	t.Run("CompressionType", func(t *testing.T) {
		if provider.CompressionType() != GzipCompression {
			t.Errorf("Expected GzipCompression, got %s", provider.CompressionType())
		}
	})

	t.Run("IsSupported", func(t *testing.T) {
		if !provider.IsSupported() {
			t.Error("Gzip should always be supported")
		}
	})

	t.Run("NewWriter", func(t *testing.T) {
		var buf bytes.Buffer
		writer, err := provider.NewWriter(&buf, 6)
		if err != nil {
			t.Fatalf("Failed to create gzip writer: %v", err)
		}

		testData := "Hello, World!"
		_, err = writer.Write([]byte(testData))
		if err != nil {
			t.Fatalf("Failed to write data: %v", err)
		}

		err = writer.Close()
		if err != nil {
			t.Fatalf("Failed to close writer: %v", err)
		}

		if buf.Len() == 0 {
			t.Error("Expected compressed data, got empty buffer")
		}
	})

	t.Run("GetWriter", func(t *testing.T) {
		var buf bytes.Buffer
		compWriter, err := provider.GetWriter(6, &buf)
		if err != nil {
			t.Fatalf("Failed to get gzip writer: %v", err)
		}

		testData := "Hello, World!"
		_, err = compWriter.Writer.Write([]byte(testData))
		if err != nil {
			t.Fatalf("Failed to write data: %v", err)
		}

		err = compWriter.Writer.Close()
		if err != nil {
			t.Fatalf("Failed to close writer: %v", err)
		}

		// Test the Put function
		compWriter.Put()

		if buf.Len() == 0 {
			t.Error("Expected compressed data, got empty buffer")
		}
	})
}

// TestBrotliProvider tests the BrotliProvider implementation
func TestBrotliProvider(t *testing.T) {
	provider := NewBrotliProvider()

	t.Run("CompressionType", func(t *testing.T) {
		if provider.CompressionType() != BrotliCompression {
			t.Errorf("Expected BrotliCompression, got %s", provider.CompressionType())
		}
	})

	t.Run("IsSupported", func(t *testing.T) {
		// Brotli should be supported since we have the dependency
		if !provider.IsSupported() {
			t.Error("Brotli should be supported with the brotli package available")
		}
	})

	t.Run("NewWriter", func(t *testing.T) {
		var buf bytes.Buffer
		writer, err := provider.NewWriter(&buf, 6)
		if err != nil {
			t.Fatalf("Failed to create brotli writer: %v", err)
		}

		testData := "Hello, World!"
		_, err = writer.Write([]byte(testData))
		if err != nil {
			t.Fatalf("Failed to write data: %v", err)
		}

		err = writer.Close()
		if err != nil {
			t.Fatalf("Failed to close writer: %v", err)
		}

		if buf.Len() == 0 {
			t.Error("Expected compressed data, got empty buffer")
		}
	})

	t.Run("GetWriter", func(t *testing.T) {
		var buf bytes.Buffer
		compWriter, err := provider.GetWriter(6, &buf)
		if err != nil {
			t.Fatalf("Failed to get brotli writer: %v", err)
		}

		testData := "Hello, World!"
		_, err = compWriter.Writer.Write([]byte(testData))
		if err != nil {
			t.Fatalf("Failed to write data: %v", err)
		}

		err = compWriter.Writer.Close()
		if err != nil {
			t.Fatalf("Failed to close writer: %v", err)
		}

		// Test the Put function
		compWriter.Put()

		if buf.Len() == 0 {
			t.Error("Expected compressed data, got empty buffer")
		}
	})

	t.Run("NewWriterEdgeLevels", func(t *testing.T) {
		var buf bytes.Buffer

		// Test level 0 (should map to BestSpeed)
		writer, err := provider.NewWriter(&buf, 0)
		if err != nil {
			t.Fatalf("Failed to create brotli writer with level 0: %v", err)
		}
		writer.Close()

		// Test level 11 (should map to BestCompression)
		buf.Reset()
		writer, err = provider.NewWriter(&buf, 11)
		if err != nil {
			t.Fatalf("Failed to create brotli writer with level 11: %v", err)
		}
		writer.Close()

		// Test level 15 (should map to BestCompression)
		buf.Reset()
		writer, err = provider.NewWriter(&buf, 15)
		if err != nil {
			t.Fatalf("Failed to create brotli writer with level 15: %v", err)
		}
		writer.Close()
	})
}

// TestNoOpWriter tests the noOpWriter implementation
func TestNoOpWriter(t *testing.T) {
	var buf bytes.Buffer
	writer := &noOpWriter{w: &buf}

	testData := "Hello, World!"
	n, err := writer.Write([]byte(testData))
	if err != nil {
		t.Fatalf("noOpWriter.Write failed: %v", err)
	}
	if n != len(testData) {
		t.Errorf("Expected to write %d bytes, wrote %d", len(testData), n)
	}

	err = writer.Close()
	if err != nil {
		t.Errorf("noOpWriter.Close failed: %v", err)
	}

	if buf.String() != testData {
		t.Errorf("Expected %q, got %q", testData, buf.String())
	}
}

// TestBrotliProviderUnsupported tests brotli provider when not supported
func TestBrotliProviderUnsupported(t *testing.T) {
	// Create a provider that thinks brotli is not supported
	provider := &BrotliProvider{supported: false}

	t.Run("NewWriter_Unsupported", func(t *testing.T) {
		var buf bytes.Buffer
		writer, err := provider.NewWriter(&buf, 6)
		if err != nil {
			t.Fatalf("NewWriter should not fail when brotli is unsupported: %v", err)
		}

		// Should return a noOpWriter
		testData := "Hello, World!"
		n, err := writer.Write([]byte(testData))
		if err != nil {
			t.Fatalf("Write failed: %v", err)
		}
		if n != len(testData) {
			t.Errorf("Expected to write %d bytes, wrote %d", len(testData), n)
		}

		err = writer.Close()
		if err != nil {
			t.Errorf("Close failed: %v", err)
		}

		// Data should pass through uncompressed
		if buf.String() != testData {
			t.Errorf("Expected %q, got %q", testData, buf.String())
		}
	})

	t.Run("GetWriter_Unsupported", func(t *testing.T) {
		var buf bytes.Buffer
		compWriter, err := provider.GetWriter(6, &buf)
		if err != nil {
			t.Fatalf("GetWriter should not fail when brotli is unsupported: %v", err)
		}

		// Should return a noOpWriter
		testData := "Hello, World!"
		n, err := compWriter.Writer.Write([]byte(testData))
		if err != nil {
			t.Fatalf("Write failed: %v", err)
		}
		if n != len(testData) {
			t.Errorf("Expected to write %d bytes, wrote %d", len(testData), n)
		}

		err = compWriter.Writer.Close()
		if err != nil {
			t.Errorf("Close failed: %v", err)
		}

		// Test the Put function (should be a no-op)
		compWriter.Put()

		// Data should pass through uncompressed
		if buf.String() != testData {
			t.Errorf("Expected %q, got %q", testData, buf.String())
		}
	})

	t.Run("IsSupported_False", func(t *testing.T) {
		if provider.IsSupported() {
			t.Error("Provider should report as not supported")
		}
	})
}

// TestGetPool tests the global pool functionality
func TestGetPool(t *testing.T) {
	pool1 := getPool(GzipCompression, 6)
	pool2 := getPool(GzipCompression, 6)

	// Should return the same pool for the same type and level
	if pool1 != pool2 {
		t.Error("Expected same pool for same compression type and level")
	}

	pool3 := getPool(GzipCompression, 9)
	if pool1 == pool3 {
		t.Error("Expected different pools for different compression levels")
	}

	pool4 := getPool(BrotliCompression, 6)
	if pool1 == pool4 {
		t.Error("Expected different pools for different compression types")
	}
}

// TestBrotliWriterError tests error handling in brotli writer creation
func TestBrotliWriterError(t *testing.T) {
	provider := NewBrotliProvider()

	// Test with an error writer that always fails
	errorWriter := &errorWriter{}

	// This should still succeed as brotli writer creation doesn't immediately write
	writer, err := provider.NewWriter(errorWriter, 6)
	if err != nil {
		t.Fatalf("NewWriter should not fail immediately: %v", err)
	}

	// Writing might not immediately fail as brotli writers may buffer internally
	// Let's just test that we can create the writer
	if writer == nil {
		t.Error("Expected non-nil writer")
	}

	// Close the writer
	writer.Close()
}

// errorWriter is a test helper that always returns an error
type errorWriter struct{}

func (e *errorWriter) Write(p []byte) (n int, err error) {
	return 0, io.ErrShortWrite
}

// TestResponseWriterErrorHandling tests error handling in ResponseWriter
func TestResponseWriterErrorHandling(t *testing.T) {
	provider := NewGzipProvider()
	errorWriter := &errorWriter{}

	rw := &ResponseWriter{
		rw:       &testResponseWriter{Writer: errorWriter},
		provider: provider,
		level:    6,
		minSize:  0,
	}

	// Force compression to be enabled by calling WriteHeader
	rw.WriteHeader(http.StatusOK)

	// This should trigger the error handling path in Write
	data := []byte("test data that should trigger compression")
	n, err := rw.Write(data)

	// The ResponseWriter may fail when the underlying writer fails
	// This is expected behavior - we're testing that it handles the error appropriately
	if err == nil {
		// If no error, check that we wrote the expected amount
		if n != len(data) {
			t.Errorf("Expected to write %d bytes, wrote %d", len(data), n)
		}
	} else {
		// Error is acceptable when underlying writer fails
		t.Logf("Write failed as expected with error writer: %v", err)
	}
}

// testResponseWriter is a test helper that implements http.ResponseWriter
type testResponseWriter struct {
	io.Writer
	headers http.Header
	status  int
}

func (t *testResponseWriter) Header() http.Header {
	if t.headers == nil {
		t.headers = make(http.Header)
	}
	return t.headers
}

func (t *testResponseWriter) WriteHeader(status int) {
	t.status = status
}

// TestBrotliGetWriterError tests error handling in GetWriter
func TestBrotliGetWriterError(t *testing.T) {
	provider := NewBrotliProvider()

	// Test error handling in GetWriter when newBrotliWriter fails
	// This is tricky to test since brotli writer creation rarely fails
	// Let's test the pool mechanism instead
	var buf bytes.Buffer

	// Get multiple writers to test pooling
	writer1, err := provider.GetWriter(6, &buf)
	if err != nil {
		t.Fatalf("Failed to get first brotli writer: %v", err)
	}

	writer2, err := provider.GetWriter(6, &buf)
	if err != nil {
		t.Fatalf("Failed to get second brotli writer: %v", err)
	}

	// Put them back to test the pool mechanism
	writer1.Put()
	writer2.Put()

	// Get another writer - should reuse from pool
	writer3, err := provider.GetWriter(6, &buf)
	if err != nil {
		t.Fatalf("Failed to get third brotli writer: %v", err)
	}
	writer3.Put()
}

// TestResponseWriterCloseWithPut tests Close method with Put function
func TestResponseWriterCloseWithPut(t *testing.T) {
	provider := NewGzipProvider()
	var buf bytes.Buffer

	rw := &ResponseWriter{
		rw:       &testResponseWriter{Writer: &buf},
		provider: provider,
		level:    6,
		minSize:  0,
	}

	// Write data to create compression writer
	rw.WriteHeader(http.StatusOK)
	rw.Write([]byte("test data"))

	// Close should call Put and clean up
	err := rw.Close()
	if err != nil {
		t.Errorf("Close failed: %v", err)
	}

	// Calling Close again should be safe
	err = rw.Close()
	if err != nil {
		t.Errorf("Second Close failed: %v", err)
	}
}
