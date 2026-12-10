package config

import (
	"os"
	"testing"
	"time"
)

var allKeys = []string{
	"HTTP_ADDR", "DATABASE_URL", "LOG_LEVEL", "CACHE_TTL", "CACHE_MAX_ENTRIES",
	"RATE_LIMIT_ENABLED", "RATE_LIMIT_RPS", "RATE_LIMIT_BURST", "TRUST_PROXY_HEADERS",
	"DB_MAX_CONNS", "READ_HEADER_TIMEOUT", "READ_TIMEOUT", "WRITE_TIMEOUT",
	"IDLE_TIMEOUT", "SHUTDOWN_TIMEOUT", "METRICS_PATH",
}

func clearEnv(t *testing.T) {
	t.Helper()
	for _, k := range allKeys {
		os.Unsetenv(k)
	}
}

func assertStr(t *testing.T, name, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("%s = %q, want %q", name, got, want)
	}
}

func assertInt(t *testing.T, name string, got, want int) {
	t.Helper()
	if got != want {
		t.Errorf("%s = %d, want %d", name, got, want)
	}
}

func assertFloat(t *testing.T, name string, got, want float64) {
	t.Helper()
	if got != want {
		t.Errorf("%s = %v, want %v", name, got, want)
	}
}

func assertBool(t *testing.T, name string, got, want bool) {
	t.Helper()
	if got != want {
		t.Errorf("%s = %v, want %v", name, got, want)
	}
}

func assertDur(t *testing.T, name string, got, want time.Duration) {
	t.Helper()
	if got != want {
		t.Errorf("%s = %v, want %v", name, got, want)
	}
}

func TestLoadDefaults(t *testing.T) {
	clearEnv(t)
	t.Setenv("DATABASE_URL", "postgres://user:pass@localhost:5432/tbstore")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	assertStr(t, "HTTPAddr", cfg.HTTPAddr, ":8080")
	assertStr(t, "DatabaseURL", cfg.DatabaseURL, "postgres://user:pass@localhost:5432/tbstore")
	assertStr(t, "LogLevel", cfg.LogLevel, "info")
	assertDur(t, "CacheTTL", cfg.CacheTTL, 30*time.Second)
	assertInt(t, "CacheMaxEntries", cfg.CacheMaxEntries, 2000)
	assertBool(t, "RateLimitEnabled", cfg.RateLimitEnabled, true)
	assertFloat(t, "RateLimitRPS", cfg.RateLimitRPS, 300)
	assertInt(t, "RateLimitBurst", cfg.RateLimitBurst, 600)
	assertBool(t, "TrustProxyHeaders", cfg.TrustProxyHeaders, false)
	assertInt(t, "DBMaxConns", cfg.DBMaxConns, 25)
	assertDur(t, "ReadHeaderTimeout", cfg.ReadHeaderTimeout, 5*time.Second)
	assertDur(t, "ReadTimeout", cfg.ReadTimeout, 15*time.Second)
	assertDur(t, "WriteTimeout", cfg.WriteTimeout, 30*time.Second)
	assertDur(t, "IdleTimeout", cfg.IdleTimeout, 120*time.Second)
	assertDur(t, "ShutdownTimeout", cfg.ShutdownTimeout, 15*time.Second)
	assertStr(t, "MetricsPath", cfg.MetricsPath, "/metrics")
}

func TestLoadOverrides(t *testing.T) {
	clearEnv(t)
	t.Setenv("DATABASE_URL", "postgres://db/tb")
	t.Setenv("HTTP_ADDR", ":9090")
	t.Setenv("LOG_LEVEL", "DEBUG")
	t.Setenv("CACHE_TTL", "2m")
	t.Setenv("CACHE_MAX_ENTRIES", "50")
	t.Setenv("RATE_LIMIT_ENABLED", "false")
	t.Setenv("RATE_LIMIT_RPS", "12.5")
	t.Setenv("RATE_LIMIT_BURST", "25")
	t.Setenv("TRUST_PROXY_HEADERS", "1")
	t.Setenv("DB_MAX_CONNS", "7")
	t.Setenv("READ_HEADER_TIMEOUT", "1s")
	t.Setenv("READ_TIMEOUT", "2s")
	t.Setenv("WRITE_TIMEOUT", "3s")
	t.Setenv("IDLE_TIMEOUT", "4s")
	t.Setenv("SHUTDOWN_TIMEOUT", "5s")
	t.Setenv("METRICS_PATH", "/custom-metrics")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	assertStr(t, "HTTPAddr", cfg.HTTPAddr, ":9090")
	assertStr(t, "LogLevel", cfg.LogLevel, "debug") // lowercased
	assertDur(t, "CacheTTL", cfg.CacheTTL, 2*time.Minute)
	assertInt(t, "CacheMaxEntries", cfg.CacheMaxEntries, 50)
	assertBool(t, "RateLimitEnabled", cfg.RateLimitEnabled, false)
	assertFloat(t, "RateLimitRPS", cfg.RateLimitRPS, 12.5)
	assertInt(t, "RateLimitBurst", cfg.RateLimitBurst, 25)
	assertBool(t, "TrustProxyHeaders", cfg.TrustProxyHeaders, true)
	assertInt(t, "DBMaxConns", cfg.DBMaxConns, 7)
	assertDur(t, "ReadHeaderTimeout", cfg.ReadHeaderTimeout, time.Second)
	assertDur(t, "ReadTimeout", cfg.ReadTimeout, 2*time.Second)
	assertDur(t, "WriteTimeout", cfg.WriteTimeout, 3*time.Second)
	assertDur(t, "IdleTimeout", cfg.IdleTimeout, 4*time.Second)
	assertDur(t, "ShutdownTimeout", cfg.ShutdownTimeout, 5*time.Second)
	assertStr(t, "MetricsPath", cfg.MetricsPath, "/custom-metrics")
}

func TestLoadInvalidValuesFallBackToDefaults(t *testing.T) {
	clearEnv(t)
	t.Setenv("DATABASE_URL", "postgres://db/tb")
	t.Setenv("CACHE_TTL", "not-a-duration")
	t.Setenv("RATE_LIMIT_RPS", "abc")
	t.Setenv("DB_MAX_CONNS", "xyz")
	t.Setenv("CACHE_MAX_ENTRIES", "  ")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	assertDur(t, "CacheTTL", cfg.CacheTTL, 30*time.Second)
	assertFloat(t, "RateLimitRPS", cfg.RateLimitRPS, 300)
	assertInt(t, "DBMaxConns", cfg.DBMaxConns, 25)
	assertInt(t, "CacheMaxEntries", cfg.CacheMaxEntries, 2000)
}

func TestLoadDatabaseURLTrimmed(t *testing.T) {
	clearEnv(t)
	t.Setenv("DATABASE_URL", "  postgres://db/tb  ")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	assertStr(t, "DatabaseURL", cfg.DatabaseURL, "postgres://db/tb")
}

func TestLoadValidationErrors(t *testing.T) {
	cases := []struct {
		name  string
		setup func(t *testing.T)
	}{
		{"missing database url", func(t *testing.T) { os.Unsetenv("DATABASE_URL") }},
		{"bad log level", func(t *testing.T) { t.Setenv("LOG_LEVEL", "trace") }},
		{"zero cache ttl", func(t *testing.T) { t.Setenv("CACHE_TTL", "0s") }},
		{"negative cache ttl", func(t *testing.T) { t.Setenv("CACHE_TTL", "-5s") }},
		{"zero max entries", func(t *testing.T) { t.Setenv("CACHE_MAX_ENTRIES", "0") }},
		{"zero rps", func(t *testing.T) { t.Setenv("RATE_LIMIT_RPS", "0") }},
		{"zero burst", func(t *testing.T) { t.Setenv("RATE_LIMIT_BURST", "0") }},
		{"zero db conns", func(t *testing.T) { t.Setenv("DB_MAX_CONNS", "0") }},
		{"zero shutdown timeout", func(t *testing.T) { t.Setenv("SHUTDOWN_TIMEOUT", "0s") }},
		{"metrics path without slash", func(t *testing.T) { t.Setenv("METRICS_PATH", "metrics") }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			clearEnv(t)
			t.Setenv("DATABASE_URL", "postgres://db/tb")
			tc.setup(t)
			if _, err := Load(); err == nil {
				t.Fatal("Load() expected error, got nil")
			}
		})
	}
}

func TestValidateAcceptsValidConfig(t *testing.T) {
	cfg := Config{
		HTTPAddr:        ":8080",
		DatabaseURL:     "postgres://db/tb",
		LogLevel:        "info",
		CacheTTL:        time.Second,
		CacheMaxEntries: 1,
		RateLimitRPS:    1,
		RateLimitBurst:  1,
		DBMaxConns:      1,
		ShutdownTimeout: time.Second,
		MetricsPath:     "/metrics",
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("Validate() error = %v", err)
	}
}
