package httpapi

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRequestIDGeneratedAndEchoed(t *testing.T) {
	var seenID string
	h := RequestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenID = RequestIDFromContext(r.Context())
		w.WriteHeader(http.StatusOK)
	}))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))

	id := w.Header().Get("X-Request-ID")
	if len(id) != 32 {
		t.Errorf("generated id = %q (len %d), want 32 hex chars", id, len(id))
	}
	if id != seenID {
		t.Errorf("context id %q != header id %q", seenID, id)
	}
}

func TestRequestIDPassthrough(t *testing.T) {
	var seenID string
	h := RequestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenID = RequestIDFromContext(r.Context())
		w.WriteHeader(http.StatusOK)
	}))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-Request-ID", "trace-abc_123.XY")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)

	if w.Header().Get("X-Request-ID") != "trace-abc_123.XY" {
		t.Errorf("header = %q, want passthrough", w.Header().Get("X-Request-ID"))
	}
	if seenID != "trace-abc_123.XY" {
		t.Errorf("context id = %q", seenID)
	}
}

func TestRequestIDRejectsInvalid(t *testing.T) {
	h := RequestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	cases := []string{
		"bad\ninjection",         // control character
		"has space",              // space
		strings.Repeat("x", 200), // too long
		"",                       // empty
		"id;drop-table",          // semicolon
	}
	for _, bad := range cases {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("X-Request-ID", bad)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		id := w.Header().Get("X-Request-ID")
		if id == bad && bad != "" {
			t.Errorf("invalid id %q was passed through", bad)
		}
		if len(id) != 32 {
			t.Errorf("replacement id %q should be 32 hex chars", id)
		}
	}
}

func TestClientIP(t *testing.T) {
	cases := []struct {
		name       string
		remoteAddr string
		xff        string
		trustProxy bool
		want       string
	}{
		{"remote addr with port", "203.0.113.7:5555", "", false, "203.0.113.7"},
		{"remote addr without port", "203.0.113.7", "", false, "203.0.113.7"},
		{"xff honoured when trusted", "203.0.113.7:5555", "198.51.100.3, 198.51.100.4", true, "198.51.100.3"},
		{"xff ignored without trust", "203.0.113.7:5555", "198.51.100.3", false, "203.0.113.7"},
		{"invalid xff falls back", "203.0.113.7:5555", "not-an-ip", true, "203.0.113.7"},
		{"empty xff falls back", "203.0.113.7:5555", "", true, "203.0.113.7"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			r.RemoteAddr = tc.remoteAddr
			if tc.xff != "" {
				r.Header.Set("X-Forwarded-For", tc.xff)
			}
			if got := ClientIP(r, tc.trustProxy); got != tc.want {
				t.Errorf("ClientIP = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestRecoveryMiddleware(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))
	h := Recovery(logger)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("boom")
	}))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/panic", nil))

	if w.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", w.Code)
	}
	resp := decodeError(t, w)
	if resp.Error.Code != "internal_error" {
		t.Errorf("error code = %q, want internal_error", resp.Error.Code)
	}
	if !strings.Contains(buf.String(), "panic recovered") {
		t.Errorf("log output = %q, want panic entry", buf.String())
	}
}

func gzipDecode(t *testing.T, b []byte) string {
	t.Helper()
	r, err := gzip.NewReader(bytes.NewReader(b))
	if err != nil {
		t.Fatalf("gzip.NewReader: %v", err)
	}
	defer r.Close()
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("gzip read: %v", err)
	}
	return string(out)
}

func TestCompressMiddleware(t *testing.T) {
	payload := strings.Repeat(`{"message":"здравствуйте мир и зубные щётки"},`, 20)

	newHandler := func(contentType string, status int) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", contentType)
			w.WriteHeader(status)
			if status != http.StatusNoContent {
				_, _ = w.Write([]byte(payload))
			}
		})
	}

	t.Run("json compressed when accepted", func(t *testing.T) {
		h := Compress(newHandler("application/json; charset=utf-8", http.StatusOK))
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("Accept-Encoding", "gzip, deflate")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)

		if w.Header().Get("Content-Encoding") != "gzip" {
			t.Fatalf("Content-Encoding = %q, want gzip", w.Header().Get("Content-Encoding"))
		}
		if !strings.Contains(w.Header().Get("Vary"), "Accept-Encoding") {
			t.Error("Vary should mention Accept-Encoding")
		}
		if got := gzipDecode(t, w.Body.Bytes()); got != payload {
			t.Errorf("decompressed body mismatch (len %d vs %d)", len(got), len(payload))
		}
	})

	t.Run("plain when client does not accept gzip", func(t *testing.T) {
		h := Compress(newHandler("application/json", http.StatusOK))
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
		if w.Header().Get("Content-Encoding") != "" {
			t.Error("body should not be compressed")
		}
		if w.Body.String() != payload {
			t.Error("body should be plain payload")
		}
	})

	t.Run("text compressed", func(t *testing.T) {
		h := Compress(newHandler("text/plain", http.StatusOK))
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("Accept-Encoding", "gzip")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Header().Get("Content-Encoding") != "gzip" {
			t.Error("text/plain should be compressed")
		}
	})

	t.Run("binary not compressed", func(t *testing.T) {
		h := Compress(newHandler("application/octet-stream", http.StatusOK))
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("Accept-Encoding", "gzip")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Header().Get("Content-Encoding") != "" {
			t.Error("octet-stream should not be compressed")
		}
	})

	t.Run("204 not compressed", func(t *testing.T) {
		h := Compress(newHandler("application/json", http.StatusNoContent))
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("Accept-Encoding", "gzip")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != http.StatusNoContent {
			t.Errorf("status = %d", w.Code)
		}
		if w.Header().Get("Content-Encoding") != "" {
			t.Error("204 should not be compressed")
		}
	})
}

func TestSecurityHeaders(t *testing.T) {
	h := SecurityHeaders(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))

	if got := w.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Errorf("X-Content-Type-Options = %q", got)
	}
	if got := w.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q", got)
	}
	if got := w.Header().Get("Referrer-Policy"); got == "" {
		t.Error("Referrer-Policy should be set")
	}
}

func TestLoggingMiddleware(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))
	// RequestID is part of the production chain, so the test wraps it too.
	h := RequestID(Logging(logger)("GET /api/v1/test")(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
	})))
	req := httptest.NewRequest(http.MethodGet, "/api/v1/test", nil)
	req.Header.Set("X-Request-ID", "req-log-test")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)

	var entry map[string]any
	if err := json.Unmarshal(buf.Bytes(), &entry); err != nil {
		t.Fatalf("log line is not JSON: %v (%q)", err, buf.String())
	}
	if entry["route"] != "GET /api/v1/test" || entry["status"] != float64(http.StatusCreated) || entry["method"] != http.MethodGet {
		t.Errorf("log entry = %v", entry)
	}
	if entry["request_id"] != "req-log-test" {
		t.Errorf("request_id = %v", entry["request_id"])
	}
}

func TestStatusWriter(t *testing.T) {
	rec := httptest.NewRecorder()
	sw := &statusWriter{ResponseWriter: rec, status: http.StatusOK}

	// Implicit 200 on first Write.
	if _, err := sw.Write([]byte("x")); err != nil {
		t.Fatalf("Write: %v", err)
	}
	if sw.status != http.StatusOK || rec.Code != http.StatusOK {
		t.Errorf("implicit status = %d/%d, want 200", sw.status, rec.Code)
	}
	// Second WriteHeader is ignored.
	sw.WriteHeader(http.StatusNotFound)
	if sw.status != http.StatusOK {
		t.Errorf("status changed after second WriteHeader: %d", sw.status)
	}
	// Explicit code recorded.
	sw2 := &statusWriter{ResponseWriter: httptest.NewRecorder(), status: http.StatusOK}
	sw2.WriteHeader(http.StatusTeapot)
	if sw2.status != http.StatusTeapot {
		t.Errorf("status = %d, want 418", sw2.status)
	}
}
