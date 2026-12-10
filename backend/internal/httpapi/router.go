// Package httpapi is the HTTP transport: routing, handlers and the
// middleware chain (request ID, recovery, logging, metrics, rate
// limiting, compression, security headers).
package httpapi

import (
	"context"
	"io"
	"log/slog"
	"net/http"

	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/basalt-test/tbstore/backend/internal/service"
)

// ServerOptions bundles the Server dependencies.
type ServerOptions struct {
	Catalog     *service.CatalogService
	Orders      *service.OrderService
	Ready       func(ctx context.Context) error // readiness dependency check
	Metrics     *Metrics                        // nil disables /metrics
	MetricsPath string                          // default "/metrics"
	Limiter     *RateLimiter                    // nil disables rate limiting
	TrustProxy  bool                            // honour X-Forwarded-For
	Logger      *slog.Logger                    // default slog.Default()
}

// Server exposes the store API.
type Server struct {
	catalog     *service.CatalogService
	orders      *service.OrderService
	ready       func(ctx context.Context) error
	metrics     *Metrics
	metricsPath string
	limiter     *RateLimiter
	trustProxy  bool
	logger      *slog.Logger
}

// NewServer wires an API server from options.
func NewServer(opts ServerOptions) *Server {
	s := &Server{
		catalog:     opts.Catalog,
		orders:      opts.Orders,
		ready:       opts.Ready,
		metrics:     opts.Metrics,
		metricsPath: opts.MetricsPath,
		limiter:     opts.Limiter,
		trustProxy:  opts.TrustProxy,
		logger:      opts.Logger,
	}
	if s.logger == nil {
		s.logger = slog.New(slog.NewJSONHandler(io.Discard, nil))
	}
	if s.metricsPath == "" {
		s.metricsPath = "/metrics"
	}
	return s
}

type routeOpts struct {
	skipLog       bool // high-frequency probes
	skipRateLimit bool // probes and metrics
}

// Router builds the root http.Handler with the full middleware chain:
// per-route (metrics -> rate limit -> logging) inside a global
// (request ID -> recovery -> security headers -> compression) wrapper.
func (s *Server) Router() http.Handler {
	mux := http.NewServeMux()

	s.route(mux, "GET", "/api/v1/healthz", s.handleHealth, routeOpts{skipLog: true, skipRateLimit: true})
	s.route(mux, "GET", "/api/v1/readyz", s.handleReady, routeOpts{skipLog: true, skipRateLimit: true})
	s.route(mux, "GET", "/api/v1/categories", s.handleCategories, routeOpts{})
	s.route(mux, "GET", "/api/v1/brands", s.handleBrands, routeOpts{})
	s.route(mux, "GET", "/api/v1/products", s.handleListProducts, routeOpts{})
	s.route(mux, "GET", "/api/v1/products/{slug}", s.handleGetProduct, routeOpts{})
	s.route(mux, "POST", "/api/v1/orders", s.handleCreateOrder, routeOpts{})
	s.route(mux, "GET", "/api/v1/orders/{number}", s.handleGetOrder, routeOpts{})

	if s.metrics != nil {
		pattern := "GET " + s.metricsPath
		mux.Handle(pattern, s.metrics.Middleware(pattern)(
			promhttp.HandlerFor(s.metrics.Registry(), promhttp.HandlerOpts{}),
		))
	}

	mux.HandleFunc("/", s.handleNotFound)

	return RequestID(
		Recovery(s.logger)(
			SecurityHeaders(
				Compress(mux),
			),
		),
	)
}

// route registers one endpoint wrapped in the per-route chain.
func (s *Server) route(mux *http.ServeMux, method, pattern string, h http.HandlerFunc, opts routeOpts) {
	full := method + " " + pattern
	var handler http.Handler = h
	if !opts.skipLog {
		handler = Logging(s.logger)(full)(handler)
	}
	if s.limiter != nil && !opts.skipRateLimit {
		handler = s.limiter.Middleware(s.trustProxy)(handler)
	}
	if s.metrics != nil {
		handler = s.metrics.Middleware(full)(handler)
	}
	mux.Handle(full, handler)
}
