package compression

import (
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/goflash/flash/v2"
)

func TestGzipMiddleware(t *testing.T) {
	a := flash.New()
	a.Use(Gzip())
	a.GET("/", func(c flash.Ctx) error {
		return c.String(http.StatusOK, "hello world")
	})

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Accept-Encoding", "gzip")
	a.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if rec.Header().Get("Content-Encoding") != "gzip" {
		t.Fatalf("expected gzip encoding, got %s", rec.Header().Get("Content-Encoding"))
	}
	if rec.Header().Get("Vary") != "Accept-Encoding" {
		t.Fatalf("expected Vary: Accept-Encoding, got %s", rec.Header().Get("Vary"))
	}
}

func TestGzipNoAcceptEncoding(t *testing.T) {
	a := flash.New()
	a.Use(Gzip())
	a.GET("/", func(c flash.Ctx) error {
		return c.String(http.StatusOK, "hello world")
	})

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	// No Accept-Encoding header
	a.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if rec.Header().Get("Content-Encoding") != "" {
		t.Fatalf("expected no encoding, got %s", rec.Header().Get("Content-Encoding"))
	}
}

func TestGzipHeadRequest(t *testing.T) {
	a := flash.New()
	a.Use(Gzip())
	a.HEAD("/", func(c flash.Ctx) error {
		return c.String(http.StatusOK, "hello world")
	})

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodHead, "/", nil)
	req.Header.Set("Accept-Encoding", "gzip")
	a.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if rec.Header().Get("Content-Encoding") != "" {
		t.Fatalf("expected no encoding for HEAD, got %s", rec.Header().Get("Content-Encoding"))
	}
}

func TestGzipCustomLevel(t *testing.T) {
	a := flash.New()
	a.Use(Gzip(CompressionConfig{Level: 9}))
	a.GET("/", func(c flash.Ctx) error {
		return c.String(http.StatusOK, "hello world")
	})

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Accept-Encoding", "gzip")
	a.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if rec.Header().Get("Content-Encoding") != "gzip" {
		t.Fatalf("expected gzip encoding, got %s", rec.Header().Get("Content-Encoding"))
	}
}

func TestGzipMinSize(t *testing.T) {
	a := flash.New()
	a.Use(Gzip(CompressionConfig{MinSize: 100}))
	a.GET("/", func(c flash.Ctx) error {
		return c.String(http.StatusOK, "small") // 5 bytes < 100
	})

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Accept-Encoding", "gzip")
	a.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if rec.Header().Get("Content-Encoding") != "" {
		t.Fatalf("expected no encoding for small response, got %s", rec.Header().Get("Content-Encoding"))
	}
}

func TestGzipDecompression(t *testing.T) {
	a := flash.New()
	a.Use(Gzip())
	a.GET("/", func(c flash.Ctx) error {
		return c.String(http.StatusOK, "hello world")
	})

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Accept-Encoding", "gzip")
	a.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if rec.Header().Get("Content-Encoding") != "gzip" {
		t.Fatalf("expected gzip encoding, got %s", rec.Header().Get("Content-Encoding"))
	}

	// Verify the response is actually compressed
	body := rec.Body.Bytes()
	if len(body) == 0 {
		t.Fatalf("expected non-empty response body")
	}

	// Try to decompress to verify it's valid gzip
	reader, err := gzip.NewReader(strings.NewReader(string(body)))
	if err != nil {
		t.Fatalf("failed to create gzip reader: %v", err)
	}
	defer reader.Close()

	decompressed, err := io.ReadAll(reader)
	if err != nil {
		t.Fatalf("failed to decompress: %v", err)
	}

	if string(decompressed) != "hello world" {
		t.Fatalf("expected 'hello world', got '%s'", string(decompressed))
	}
}

func TestBrotliMiddleware(t *testing.T) {
	a := flash.New()
	a.Use(Brotli())
	a.GET("/", func(c flash.Ctx) error {
		return c.String(http.StatusOK, "hello world")
	})

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Accept-Encoding", "br")
	a.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if rec.Header().Get("Content-Encoding") != "br" {
		t.Fatalf("expected br encoding, got %s", rec.Header().Get("Content-Encoding"))
	}
	if rec.Header().Get("Vary") != "Accept-Encoding" {
		t.Fatalf("expected Vary: Accept-Encoding, got %s", rec.Header().Get("Vary"))
	}
}

func TestBrotliNoAcceptEncoding(t *testing.T) {
	a := flash.New()
	a.Use(Brotli())
	a.GET("/", func(c flash.Ctx) error {
		return c.String(http.StatusOK, "hello world")
	})

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	// No Accept-Encoding header
	a.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if rec.Header().Get("Content-Encoding") != "" {
		t.Fatalf("expected no encoding, got %s", rec.Header().Get("Content-Encoding"))
	}
}

func TestBrotliHeadRequest(t *testing.T) {
	a := flash.New()
	a.Use(Brotli())
	a.HEAD("/", func(c flash.Ctx) error {
		return c.String(http.StatusOK, "hello world")
	})

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodHead, "/", nil)
	req.Header.Set("Accept-Encoding", "br")
	a.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if rec.Header().Get("Content-Encoding") != "" {
		t.Fatalf("expected no encoding for HEAD, got %s", rec.Header().Get("Content-Encoding"))
	}
}

func TestBrotliCustomLevel(t *testing.T) {
	a := flash.New()
	a.Use(Brotli(CompressionConfig{Level: 11}))
	a.GET("/", func(c flash.Ctx) error {
		return c.String(http.StatusOK, "hello world")
	})

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Accept-Encoding", "br")
	a.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if rec.Header().Get("Content-Encoding") != "br" {
		t.Fatalf("expected br encoding, got %s", rec.Header().Get("Content-Encoding"))
	}
}

func TestBrotliMinSize(t *testing.T) {
	a := flash.New()
	a.Use(Brotli(CompressionConfig{MinSize: 100}))
	a.GET("/", func(c flash.Ctx) error {
		return c.String(http.StatusOK, "small") // 5 bytes < 100
	})

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Accept-Encoding", "br")
	a.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if rec.Header().Get("Content-Encoding") != "" {
		t.Fatalf("expected no encoding for small response, got %s", rec.Header().Get("Content-Encoding"))
	}
}
