package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/basalt-test/tbstore/backend/internal/cache"
	"github.com/basalt-test/tbstore/backend/internal/domain"
	"github.com/basalt-test/tbstore/backend/internal/service"
)

// ---------------------------------------------------------------- fakes

type fakeProducts struct {
	list      domain.ProductList
	listErr   error
	listPanic bool
	lastQuery domain.ProductQuery
	listCalls int

	bySlug map[string]domain.Product

	cats   []domain.Category
	catErr error

	brands []string
}

func (f *fakeProducts) List(ctx context.Context, q domain.ProductQuery) (domain.ProductList, error) {
	f.listCalls++
	f.lastQuery = q
	if f.listPanic {
		panic("catalog exploded")
	}
	if f.listErr != nil {
		return domain.ProductList{}, f.listErr
	}
	return f.list, nil
}

func (f *fakeProducts) GetBySlug(ctx context.Context, slug string) (domain.Product, error) {
	if p, ok := f.bySlug[slug]; ok {
		return p, nil
	}
	return domain.Product{}, domain.ErrNotFound
}

func (f *fakeProducts) ListCategories(ctx context.Context) ([]domain.Category, error) {
	if f.catErr != nil {
		return nil, f.catErr
	}
	return f.cats, nil
}

func (f *fakeProducts) ListBrands(ctx context.Context) ([]string, error) {
	return f.brands, nil
}

type fakeOrders struct {
	order     domain.Order
	createErr error
	lastInput domain.OrderInput
	lastNum   string
	getErr    error
}

func (f *fakeOrders) Create(ctx context.Context, number string, input domain.OrderInput) (domain.Order, error) {
	f.lastNum = number
	f.lastInput = input
	if f.createErr != nil {
		return domain.Order{}, f.createErr
	}
	o := f.order
	o.Number = number
	return o, nil
}

func (f *fakeOrders) GetByNumberAndEmail(ctx context.Context, number, email string) (domain.Order, error) {
	if f.getErr != nil {
		return domain.Order{}, f.getErr
	}
	o := f.order
	o.Number = number
	return o, nil
}

// --------------------------------------------------------------- helpers

func sampleProduct() domain.Product {
	return domain.Product{
		ID: 1, Slug: "vibrato-pulse-4000", Name: "Vibrato Pulse 4000",
		Brand: "Vibrato", Description: "Звуковая щётка", CategorySlug: "electric",
		PriceCents: 549000, Currency: "RUB", Rating: 4.7, ReviewsCount: 389,
		Stock: 54, Features: []string{"3 режима", "защита IPX7"}, Color: "#14B8A6",
		CreatedAt: time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC),
	}
}

func newTestServerWithOpts(t *testing.T, mutate func(*ServerOptions)) (*Server, *fakeProducts, *fakeOrders) {
	t.Helper()
	prod := &fakeProducts{
		list: domain.ProductList{
			Items: []domain.Product{sampleProduct()}, Total: 1,
			Page: 1, PageSize: 12, TotalPages: 1,
		},
		bySlug: map[string]domain.Product{"vibrato-pulse-4000": sampleProduct()},
		cats:   []domain.Category{{ID: 1, Slug: "electric", Name: "Электрические щётки", Position: 1}},
		brands: []string{"DentPro", "Vibrato"},
	}
	ord := &fakeOrders{order: domain.Order{
		ID: 7, Number: "TB-261210-ABCDEF", Status: domain.OrderStatusNew,
		TotalCents: 549000,
		Items: []domain.OrderItem{{
			ProductSlug: "vibrato-pulse-4000", Name: "Vibrato Pulse 4000",
			PriceCents: 549000, Quantity: 1, SubtotalCents: 549000,
		}},
	}}
	opts := ServerOptions{
		Catalog:     service.NewCatalogService(prod, cache.New(time.Minute, 100)),
		Orders:      service.NewOrderService(ord),
		Metrics:     NewMetrics(prometheus.NewRegistry()),
		MetricsPath: "/metrics",
		Logger:      slog.New(slog.NewJSONHandler(io.Discard, nil)),
	}
	if mutate != nil {
		mutate(&opts)
	}
	return NewServer(opts), prod, ord
}

func newTestServer(t *testing.T) (*Server, *fakeProducts, *fakeOrders) {
	return newTestServerWithOpts(t, nil)
}

func serve(h http.Handler, method, target string, body io.Reader) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, body)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}

func decodeJSON(t *testing.T, w *httptest.ResponseRecorder, v any) {
	t.Helper()
	if err := json.Unmarshal(w.Body.Bytes(), v); err != nil {
		t.Fatalf("decode body %q: %v", w.Body.String(), err)
	}
}

func decodeError(t *testing.T, w *httptest.ResponseRecorder) errorResponse {
	t.Helper()
	var resp errorResponse
	decodeJSON(t, w, &resp)
	return resp
}

func errorFieldNames(resp errorResponse) []string {
	names := make([]string, 0, len(resp.Error.Fields))
	for _, f := range resp.Error.Fields {
		names = append(names, f.Field)
	}
	return names
}

func contains(s []string, v string) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}

// ----------------------------------------------------------------- tests

func TestHealthz(t *testing.T) {
	s, _, _ := newTestServer(t)
	w := serve(s.Router(), http.MethodGet, "/api/v1/healthz", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	var body map[string]string
	decodeJSON(t, w, &body)
	if body["status"] != "ok" {
		t.Errorf("body = %v", body)
	}
}

func TestReadyzOK(t *testing.T) {
	s, _, _ := newTestServer(t) // ready == nil
	w := serve(s.Router(), http.MethodGet, "/api/v1/readyz", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
}

func TestReadyzDegraded(t *testing.T) {
	s, _, _ := newTestServerWithOpts(t, func(o *ServerOptions) {
		o.Ready = func(ctx context.Context) error { return errors.New("ping failed") }
	})
	w := serve(s.Router(), http.MethodGet, "/api/v1/readyz", nil)
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", w.Code)
	}
	var body map[string]string
	decodeJSON(t, w, &body)
	if body["status"] != "degraded" {
		t.Errorf("body = %v", body)
	}
}

func TestCategories(t *testing.T) {
	s, _, _ := newTestServer(t)
	w := serve(s.Router(), http.MethodGet, "/api/v1/categories", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d", w.Code)
	}
	var body struct {
		Categories []domain.Category `json:"categories"`
	}
	decodeJSON(t, w, &body)
	if len(body.Categories) != 1 || body.Categories[0].Slug != "electric" {
		t.Errorf("categories = %+v", body.Categories)
	}
}

func TestCategoriesError(t *testing.T) {
	s, prod, _ := newTestServer(t)
	prod.catErr = errors.New("db down")
	w := serve(s.Router(), http.MethodGet, "/api/v1/categories", nil)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", w.Code)
	}
	if resp := decodeError(t, w); resp.Error.Code != "internal_error" {
		t.Errorf("code = %q", resp.Error.Code)
	}
}

func TestBrands(t *testing.T) {
	s, _, _ := newTestServer(t)
	w := serve(s.Router(), http.MethodGet, "/api/v1/brands", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d", w.Code)
	}
	var body struct {
		Brands []string `json:"brands"`
	}
	decodeJSON(t, w, &body)
	if len(body.Brands) != 2 {
		t.Errorf("brands = %v", body.Brands)
	}
}

func TestListProductsDefaults(t *testing.T) {
	s, prod, _ := newTestServer(t)
	w := serve(s.Router(), http.MethodGet, "/api/v1/products", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d", w.Code)
	}
	// The repo must receive a normalized query.
	if prod.lastQuery.Page != 1 || prod.lastQuery.PageSize != 12 || prod.lastQuery.Sort != domain.SortNewest {
		t.Errorf("repo query = %+v", prod.lastQuery)
	}
	var body domain.ProductList
	decodeJSON(t, w, &body)
	if body.Total != 1 || len(body.Items) != 1 || body.Items[0].Slug != "vibrato-pulse-4000" {
		t.Errorf("body = %+v", body)
	}
	if body.Items[0].PriceCents != 549000 {
		t.Errorf("price_cents = %d", body.Items[0].PriceCents)
	}
}

func TestListProductsFilters(t *testing.T) {
	s, prod, _ := newTestServer(t)
	target := "/api/v1/products?category=electric&search=sonic&brands=Vibrato,dentpro" +
		"&min_price=100&max_price=9000&in_stock=true&sort=price_asc&page=2&page_size=6"
	w := serve(s.Router(), http.MethodGet, target, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d", w.Code)
	}
	q := prod.lastQuery
	if q.Category != "electric" || q.Search != "sonic" {
		t.Errorf("category/search = %q/%q", q.Category, q.Search)
	}
	if strings.Join(q.Brands, ",") != "vibrato,dentpro" {
		t.Errorf("brands = %v", q.Brands)
	}
	if q.MinPriceCents == nil || *q.MinPriceCents != 10000 {
		t.Errorf("min = %v, want 10000 (rubles -> kopecks)", q.MinPriceCents)
	}
	if q.MaxPriceCents == nil || *q.MaxPriceCents != 900000 {
		t.Errorf("max = %v, want 900000", q.MaxPriceCents)
	}
	if !q.InStockOnly || q.Sort != domain.SortPriceAsc || q.Page != 2 || q.PageSize != 6 {
		t.Errorf("query = %+v", q)
	}
}

func TestListProductsInvalidParams(t *testing.T) {
	cases := []struct {
		query  string
		fields []string
	}{
		{"?page=0", []string{"page"}},
		{"?page=abc", []string{"page"}},
		{"?page_size=100", []string{"page_size"}},
		{"?page_size=0", []string{"page_size"}},
		{"?sort=bogus", []string{"sort"}},
		{"?in_stock=maybe", []string{"in_stock"}},
		{"?min_price=abc", []string{"min_price"}},
		{"?min_price=-5", []string{"min_price"}},
		{"?max_price=999999999999", []string{"max_price"}},
		{"?category=BAD", []string{"category"}},
		{"?search=" + strings.Repeat("щ", 101), []string{"search"}},
		{"?brands=a,b,c,d,e,f,g,h,i,j,k", []string{"brands"}},
		{"?brands=" + strings.Repeat("x", 65), []string{"brands"}},
	}
	for _, tc := range cases {
		t.Run(tc.query, func(t *testing.T) {
			s, _, _ := newTestServer(t)
			w := serve(s.Router(), http.MethodGet, "/api/v1/products"+tc.query, nil)
			if w.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400 (body %q)", w.Code, w.Body.String())
			}
			resp := decodeError(t, w)
			if resp.Error.Code != "validation_error" {
				t.Errorf("code = %q", resp.Error.Code)
			}
			for _, f := range tc.fields {
				if !contains(errorFieldNames(resp), f) {
					t.Errorf("fields = %v, want %q", errorFieldNames(resp), f)
				}
			}
		})
	}
}

func TestGetProduct(t *testing.T) {
	s, _, _ := newTestServer(t)
	w := serve(s.Router(), http.MethodGet, "/api/v1/products/vibrato-pulse-4000", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d", w.Code)
	}
	var p domain.Product
	decodeJSON(t, w, &p)
	if p.Slug != "vibrato-pulse-4000" || p.PriceCents != 549000 || len(p.Features) != 2 {
		t.Errorf("product = %+v", p)
	}
}

func TestGetProductNotFound(t *testing.T) {
	s, _, _ := newTestServer(t)
	w := serve(s.Router(), http.MethodGet, "/api/v1/products/does-not-exist", nil)
	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", w.Code)
	}
	if resp := decodeError(t, w); resp.Error.Code != "not_found" {
		t.Errorf("code = %q", resp.Error.Code)
	}
}

func TestGetProductInvalidSlug(t *testing.T) {
	s, _, _ := newTestServer(t)
	w := serve(s.Router(), http.MethodGet, "/api/v1/products/UPPER_CASE", nil)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", w.Code)
	}
}

func TestCreateOrderSuccess(t *testing.T) {
	s, _, ord := newTestServer(t)
	body := `{"customer":{"name":"Иван Иванов","email":"IVAN@Example.COM","phone":"+7 999 123-45-67","address":"Москва, ул. Ленина, д. 1"},"payment_method":"card","items":[{"product_slug":"vibrato-pulse-4000","quantity":1}]}`
	w := serve(s.Router(), http.MethodPost, "/api/v1/orders", strings.NewReader(body))
	if w.Code != http.StatusCreated {
		t.Fatalf("status = %d, body = %q", w.Code, w.Body.String())
	}
	var order domain.Order
	decodeJSON(t, w, &order)
	if order.Number == "" || order.TotalCents != 549000 {
		t.Errorf("order = %+v", order)
	}
	if got := w.Header().Get("Location"); got != "/api/v1/orders/"+order.Number {
		t.Errorf("Location = %q, want /api/v1/orders/%s", got, order.Number)
	}
	// The service normalizes the email before it reaches the repo.
	if ord.lastInput.Customer.Email != "ivan@example.com" {
		t.Errorf("email at repo = %q", ord.lastInput.Customer.Email)
	}
	if ord.lastNum == "" {
		t.Error("order number was not generated")
	}
}

func TestCreateOrderValidation(t *testing.T) {
	s, _, _ := newTestServer(t)
	w := serve(s.Router(), http.MethodPost, "/api/v1/orders",
		strings.NewReader(`{"customer":{},"items":[]}`))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", w.Code)
	}
	resp := decodeError(t, w)
	if resp.Error.Code != "validation_error" {
		t.Fatalf("code = %q", resp.Error.Code)
	}
	names := errorFieldNames(resp)
	for _, f := range []string{"customer.name", "customer.email", "customer.address", "items"} {
		if !contains(names, f) {
			t.Errorf("fields = %v, want %q", names, f)
		}
	}
}

func TestCreateOrderInvalidJSON(t *testing.T) {
	s, _, _ := newTestServer(t)
	w := serve(s.Router(), http.MethodPost, "/api/v1/orders", strings.NewReader(`{"customer":`))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d", w.Code)
	}
	if resp := decodeError(t, w); resp.Error.Code != "invalid_json" {
		t.Errorf("code = %q", resp.Error.Code)
	}
}

func TestCreateOrderUnknownField(t *testing.T) {
	s, _, _ := newTestServer(t)
	w := serve(s.Router(), http.MethodPost, "/api/v1/orders", strings.NewReader(`{"foo":1}`))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", w.Code)
	}
	if resp := decodeError(t, w); resp.Error.Code != "invalid_json" {
		t.Errorf("code = %q", resp.Error.Code)
	}
}

func TestCreateOrderTrailingJSON(t *testing.T) {
	s, _, _ := newTestServer(t)
	body := `{"customer":{"name":"Иван","email":"a@b.co","address":"ул. Ленина 1"}} {"extra":true}`
	w := serve(s.Router(), http.MethodPost, "/api/v1/orders", strings.NewReader(body))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", w.Code)
	}
}

func TestCreateOrderOutOfStock(t *testing.T) {
	s, _, ord := newTestServer(t)
	ord.createErr = &domain.OutOfStockError{ProductSlug: "freshline-compact-travel", Requested: 3, Available: 1}
	body := `{"customer":{"name":"Иван","email":"a@b.co","address":"ул. Ленина 1"},"items":[{"product_slug":"freshline-compact-travel","quantity":3}]}`
	w := serve(s.Router(), http.MethodPost, "/api/v1/orders", strings.NewReader(body))
	if w.Code != http.StatusConflict {
		t.Fatalf("status = %d, want 409", w.Code)
	}
	if resp := decodeError(t, w); resp.Error.Code != "out_of_stock" {
		t.Errorf("code = %q", resp.Error.Code)
	}
}

func TestCreateOrderProductMissing(t *testing.T) {
	s, _, ord := newTestServer(t)
	ord.createErr = fmt.Errorf("%w: product %q", domain.ErrNotFound, "ghost-brush")
	body := `{"customer":{"name":"Иван","email":"a@b.co","address":"ул. Ленина 1"},"items":[{"product_slug":"ghost-brush","quantity":1}]}`
	w := serve(s.Router(), http.MethodPost, "/api/v1/orders", strings.NewReader(body))
	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", w.Code)
	}
}

func TestCreateOrderBodyTooLarge(t *testing.T) {
	s, _, _ := newTestServer(t)
	body := `{"customer":{"name":"` + strings.Repeat("а", (1<<20)+100) + `"}}`
	w := serve(s.Router(), http.MethodPost, "/api/v1/orders", strings.NewReader(body))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", w.Code)
	}
}

func TestGetOrder(t *testing.T) {
	s, _, _ := newTestServer(t)
	w := serve(s.Router(), http.MethodGet, "/api/v1/orders/TB-261210-ABCDEF?email=ivan@example.com", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d", w.Code)
	}
	var order domain.Order
	decodeJSON(t, w, &order)
	if order.Number != "TB-261210-ABCDEF" || order.TotalCents != 549000 || len(order.Items) != 1 {
		t.Errorf("order = %+v", order)
	}
}

func TestGetOrderNotFound(t *testing.T) {
	s, _, ord := newTestServer(t)
	ord.getErr = domain.ErrNotFound
	w := serve(s.Router(), http.MethodGet, "/api/v1/orders/TB-261210-XXXXXX?email=a@b.co", nil)
	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", w.Code)
	}
}

func TestGetOrderMissingEmail(t *testing.T) {
	s, _, _ := newTestServer(t)
	w := serve(s.Router(), http.MethodGet, "/api/v1/orders/TB-261210-ABCDEF", nil)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", w.Code)
	}
	resp := decodeError(t, w)
	if !contains(errorFieldNames(resp), "email") {
		t.Errorf("fields = %v, want email", errorFieldNames(resp))
	}
}

func TestUnknownRoute(t *testing.T) {
	s, _, _ := newTestServer(t)
	h := s.Router()
	for _, target := range []string{"/", "/api/v1/nope", "/api/v1"} {
		w := serve(h, http.MethodGet, target, nil)
		if w.Code != http.StatusNotFound {
			t.Errorf("%s: status = %d, want 404", target, w.Code)
		}
		if resp := decodeError(t, w); resp.Error.Code != "not_found" {
			t.Errorf("%s: code = %q", target, resp.Error.Code)
		}
	}
}

func TestMetricsEndpoint(t *testing.T) {
	s, _, _ := newTestServer(t)
	h := s.Router()
	serve(h, http.MethodGet, "/api/v1/healthz", nil)
	w := serve(h, http.MethodGet, "/metrics", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d", w.Code)
	}
	body := w.Body.String()
	if !strings.Contains(body, "tbstore_http_requests_total") {
		t.Error("metrics body should contain tbstore_http_requests_total")
	}
	if !strings.Contains(body, `route="GET /api/v1/healthz"`) {
		t.Error("metrics should include the route label of the earlier request")
	}
}

func TestRequestIDHeaderOnResponses(t *testing.T) {
	s, _, _ := newTestServer(t)
	h := s.Router()

	w := serve(h, http.MethodGet, "/api/v1/healthz", nil)
	if id := w.Header().Get("X-Request-ID"); len(id) != 32 {
		t.Errorf("generated X-Request-ID = %q", id)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/healthz", nil)
	req.Header.Set("X-Request-ID", "trace-42")
	w2 := httptest.NewRecorder()
	h.ServeHTTP(w2, req)
	if w2.Header().Get("X-Request-ID") != "trace-42" {
		t.Errorf("X-Request-ID = %q, want passthrough", w2.Header().Get("X-Request-ID"))
	}
}

func TestSecurityAndCacheHeadersOnAPI(t *testing.T) {
	s, _, _ := newTestServer(t)
	w := serve(s.Router(), http.MethodGet, "/api/v1/products", nil)
	if w.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Error("nosniff missing")
	}
	if w.Header().Get("Cache-Control") != "no-store" {
		t.Error("no-store missing")
	}
}

func TestGzipOnAPIResponses(t *testing.T) {
	s, _, _ := newTestServer(t)
	h := s.Router()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/products", nil)
	req.Header.Set("Accept-Encoding", "gzip")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Header().Get("Content-Encoding") != "gzip" {
		t.Fatalf("Content-Encoding = %q, want gzip", w.Header().Get("Content-Encoding"))
	}
	plain := gzipDecode(t, w.Body.Bytes())
	if !strings.Contains(plain, `"vibrato-pulse-4000"`) {
		t.Errorf("decompressed body = %q", plain)
	}

	w2 := serve(h, http.MethodGet, "/api/v1/products", nil)
	if w2.Header().Get("Content-Encoding") != "" {
		t.Error("body should be plain without Accept-Encoding")
	}
}

func TestRateLimitOnAPI(t *testing.T) {
	s, _, _ := newTestServerWithOpts(t, func(o *ServerOptions) {
		o.Limiter = NewRateLimiterWithClock(1000, 1, time.Now) // burst 1
	})
	h := s.Router()

	w1 := serve(h, http.MethodGet, "/api/v1/products", nil)
	if w1.Code != http.StatusOK {
		t.Fatalf("first status = %d", w1.Code)
	}
	w2 := serve(h, http.MethodGet, "/api/v1/products", nil)
	if w2.Code != http.StatusTooManyRequests {
		t.Fatalf("second status = %d, want 429", w2.Code)
	}
	// Probes bypass the limiter.
	w3 := serve(h, http.MethodGet, "/api/v1/healthz", nil)
	if w3.Code != http.StatusOK {
		t.Errorf("healthz status = %d, want 200 (probes are exempt)", w3.Code)
	}
}

func TestRecoveryThroughRouter(t *testing.T) {
	s, prod, _ := newTestServer(t)
	prod.listPanic = true
	w := serve(s.Router(), http.MethodGet, "/api/v1/products", nil)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", w.Code)
	}
	if resp := decodeError(t, w); resp.Error.Code != "internal_error" {
		t.Errorf("code = %q", resp.Error.Code)
	}
}
