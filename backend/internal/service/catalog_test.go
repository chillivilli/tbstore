package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/basalt-test/tbstore/backend/internal/cache"
	"github.com/basalt-test/tbstore/backend/internal/domain"
)

type fakeProductRepo struct {
	listFunc  func(ctx context.Context, q domain.ProductQuery) (domain.ProductList, error)
	listCalls int
	lastQuery domain.ProductQuery

	bySlug   map[string]domain.Product
	getCalls int
	lastSlug string

	cats     []domain.Category
	catCalls int
	catErr   error

	brands     []string
	brandCalls int
	brandErr   error
}

func (f *fakeProductRepo) List(ctx context.Context, q domain.ProductQuery) (domain.ProductList, error) {
	f.listCalls++
	f.lastQuery = q
	if f.listFunc != nil {
		return f.listFunc(ctx, q)
	}
	return domain.ProductList{Items: []domain.Product{{Slug: "default"}}}, nil
}

func (f *fakeProductRepo) GetBySlug(ctx context.Context, slug string) (domain.Product, error) {
	f.getCalls++
	f.lastSlug = slug
	if p, ok := f.bySlug[slug]; ok {
		return p, nil
	}
	return domain.Product{}, domain.ErrNotFound
}

func (f *fakeProductRepo) ListCategories(ctx context.Context) ([]domain.Category, error) {
	f.catCalls++
	if f.catErr != nil {
		return nil, f.catErr
	}
	return f.cats, nil
}

func (f *fakeProductRepo) ListBrands(ctx context.Context) ([]string, error) {
	f.brandCalls++
	if f.brandErr != nil {
		return nil, f.brandErr
	}
	return f.brands, nil
}

func ptrCents(v int64) *int64 { return &v }

func TestNormalizeQuery(t *testing.T) {
	cases := []struct {
		name string
		in   domain.ProductQuery
		want domain.ProductQuery
	}{
		{
			name: "zero values get defaults",
			in:   domain.ProductQuery{},
			want: domain.ProductQuery{Page: 1, PageSize: domain.DefaultPerPage, Sort: domain.SortNewest},
		},
		{
			name: "negative page clamped",
			in:   domain.ProductQuery{Page: -5, PageSize: 12, Sort: domain.SortNewest},
			want: domain.ProductQuery{Page: 1, PageSize: 12, Sort: domain.SortNewest},
		},
		{
			name: "oversized page size clamped to default",
			in:   domain.ProductQuery{Page: 1, PageSize: 100, Sort: domain.SortNewest},
			want: domain.ProductQuery{Page: 1, PageSize: domain.DefaultPerPage, Sort: domain.SortNewest},
		},
		{
			name: "max page size preserved",
			in:   domain.ProductQuery{Page: 1, PageSize: domain.MaxPerPage, Sort: domain.SortNewest},
			want: domain.ProductQuery{Page: 1, PageSize: domain.MaxPerPage, Sort: domain.SortNewest},
		},
		{
			name: "unknown sort falls back to newest",
			in:   domain.ProductQuery{Page: 1, PageSize: 12, Sort: "bogus"},
			want: domain.ProductQuery{Page: 1, PageSize: 12, Sort: domain.SortNewest},
		},
		{
			name: "valid sort preserved",
			in:   domain.ProductQuery{Page: 1, PageSize: 12, Sort: domain.SortPriceAsc},
			want: domain.ProductQuery{Page: 1, PageSize: 12, Sort: domain.SortPriceAsc},
		},
		{
			name: "search trimmed",
			in:   domain.ProductQuery{Page: 1, PageSize: 12, Sort: domain.SortNewest, Search: "  sonic x  "},
			want: domain.ProductQuery{Page: 1, PageSize: 12, Sort: domain.SortNewest, Search: "sonic x"},
		},
		{
			name: "category lowercased and trimmed",
			in:   domain.ProductQuery{Page: 1, PageSize: 12, Sort: domain.SortNewest, Category: "  ELECTRIC "},
			want: domain.ProductQuery{Page: 1, PageSize: 12, Sort: domain.SortNewest, Category: "electric"},
		},
		{
			name: "brands deduped, trimmed, lowercased",
			in: domain.ProductQuery{
				Page: 1, PageSize: 12, Sort: domain.SortNewest,
				Brands: []string{" Vibrato ", "vibrato", "", "DentPro"},
			},
			want: domain.ProductQuery{
				Page: 1, PageSize: 12, Sort: domain.SortNewest,
				Brands: []string{"vibrato", "dentpro"},
			},
		},
		{
			name: "swapped price range",
			in: domain.ProductQuery{
				Page: 1, PageSize: 12, Sort: domain.SortNewest,
				MinPriceCents: ptrCents(50000), MaxPriceCents: ptrCents(10000),
			},
			want: domain.ProductQuery{
				Page: 1, PageSize: 12, Sort: domain.SortNewest,
				MinPriceCents: ptrCents(10000), MaxPriceCents: ptrCents(50000),
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := NormalizeQuery(tc.in)
			if got.Page != tc.want.Page || got.PageSize != tc.want.PageSize || got.Sort != tc.want.Sort {
				t.Errorf("page/size/sort = %d/%d/%v, want %d/%d/%v",
					got.Page, got.PageSize, got.Sort, tc.want.Page, tc.want.PageSize, tc.want.Sort)
			}
			if got.Search != tc.want.Search || got.Category != tc.want.Category {
				t.Errorf("search/category = %q/%q, want %q/%q", got.Search, got.Category, tc.want.Search, tc.want.Category)
			}
			if strings.Join(got.Brands, ",") != strings.Join(tc.want.Brands, ",") {
				t.Errorf("brands = %v, want %v", got.Brands, tc.want.Brands)
			}
			if !samePtr(got.MinPriceCents, tc.want.MinPriceCents) || !samePtr(got.MaxPriceCents, tc.want.MaxPriceCents) {
				t.Errorf("price range = %v..%v, want %v..%v", deref(got.MinPriceCents), deref(got.MaxPriceCents), deref(tc.want.MinPriceCents), deref(tc.want.MaxPriceCents))
			}
		})
	}
}

func samePtr(a, b *int64) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

func deref(p *int64) int64 {
	if p == nil {
		return -1
	}
	return *p
}

func TestNormalizeQueryTruncatesLongSearch(t *testing.T) {
	long := strings.Repeat("щ", MaxSearchRunes+50)
	got := NormalizeQuery(domain.ProductQuery{Search: long})
	if runes := []rune(got.Search); len(runes) != MaxSearchRunes {
		t.Errorf("search length = %d runes, want %d", len(runes), MaxSearchRunes)
	}
}

func TestListProductsCaching(t *testing.T) {
	repo := &fakeProductRepo{
		listFunc: func(ctx context.Context, q domain.ProductQuery) (domain.ProductList, error) {
			return domain.ProductList{
				Items:    []domain.Product{{Slug: "p1"}},
				Total:    1,
				Page:     q.Page,
				PageSize: q.PageSize,
			}, nil
		},
	}
	svc := NewCatalogService(repo, cache.New(time.Minute, 100))
	ctx := context.Background()

	q := domain.ProductQuery{Page: 1, PageSize: 12, Sort: domain.SortNewest}
	if _, err := svc.ListProducts(ctx, q); err != nil {
		t.Fatalf("first call: %v", err)
	}
	if _, err := svc.ListProducts(ctx, q); err != nil {
		t.Fatalf("second call: %v", err)
	}
	if repo.listCalls != 1 {
		t.Errorf("repo calls = %d, want 1 (second served from cache)", repo.listCalls)
	}

	// An equivalent but non-normalized query must hit the same cache key.
	equiv := domain.ProductQuery{Page: 0, PageSize: 0} // -> 1/12/newest
	if _, err := svc.ListProducts(ctx, equiv); err != nil {
		t.Fatalf("equivalent call: %v", err)
	}
	if repo.listCalls != 1 {
		t.Errorf("repo calls = %d, want 1 (normalized query should hit cache)", repo.listCalls)
	}

	other := domain.ProductQuery{Page: 2, PageSize: 12, Sort: domain.SortNewest}
	if _, err := svc.ListProducts(ctx, other); err != nil {
		t.Fatalf("other call: %v", err)
	}
	if repo.listCalls != 2 {
		t.Errorf("repo calls = %d, want 2", repo.listCalls)
	}
	if repo.lastQuery.Page != 2 {
		t.Errorf("last query page = %d, want 2", repo.lastQuery.Page)
	}
}

func TestListProductsPropagatesErrorAndDoesNotCache(t *testing.T) {
	repo := &fakeProductRepo{
		listFunc: func(ctx context.Context, q domain.ProductQuery) (domain.ProductList, error) {
			return domain.ProductList{}, errors.New("db down")
		},
	}
	svc := NewCatalogService(repo, cache.New(time.Minute, 100))
	ctx := context.Background()

	if _, err := svc.ListProducts(ctx, domain.ProductQuery{Page: 1, PageSize: 12, Sort: domain.SortNewest}); err == nil {
		t.Fatal("expected error")
	}
	if _, err := svc.ListProducts(ctx, domain.ProductQuery{Page: 1, PageSize: 12, Sort: domain.SortNewest}); err == nil {
		t.Fatal("expected error on second call (failures must not be cached)")
	}
	if repo.listCalls != 2 {
		t.Errorf("repo calls = %d, want 2", repo.listCalls)
	}
}

func TestGetProductCaching(t *testing.T) {
	repo := &fakeProductRepo{
		bySlug: map[string]domain.Product{
			"vibrato-pulse-4000": {Slug: "vibrato-pulse-4000", Name: "Vibrato Pulse 4000"},
		},
	}
	svc := NewCatalogService(repo, cache.New(time.Minute, 100))
	ctx := context.Background()

	// Slug is normalized to lowercase before lookup.
	p, err := svc.GetProduct(ctx, " Vibrato-Pulse-4000 ")
	if err != nil {
		t.Fatalf("GetProduct: %v", err)
	}
	if p.Name != "Vibrato Pulse 4000" {
		t.Errorf("name = %q", p.Name)
	}
	if repo.lastSlug != "vibrato-pulse-4000" {
		t.Errorf("repo slug = %q", repo.lastSlug)
	}
	if _, err := svc.GetProduct(ctx, "vibrato-pulse-4000"); err != nil {
		t.Fatalf("second GetProduct: %v", err)
	}
	if repo.getCalls != 1 {
		t.Errorf("repo calls = %d, want 1", repo.getCalls)
	}
}

func TestGetProductNotFoundNotCached(t *testing.T) {
	repo := &fakeProductRepo{bySlug: map[string]domain.Product{}}
	svc := NewCatalogService(repo, cache.New(time.Minute, 100))
	ctx := context.Background()

	for i := 0; i < 2; i++ {
		if _, err := svc.GetProduct(ctx, "missing"); !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("call %d: err = %v, want ErrNotFound", i, err)
		}
	}
	if repo.getCalls != 2 {
		t.Errorf("repo calls = %d, want 2 (misses must not be cached)", repo.getCalls)
	}
}

func TestCategoriesAndBrandsCaching(t *testing.T) {
	repo := &fakeProductRepo{
		cats:   []domain.Category{{Slug: "electric", Name: "Электрические"}},
		brands: []string{"Vibrato", "DentPro"},
	}
	svc := NewCatalogService(repo, cache.New(time.Minute, 100))
	ctx := context.Background()

	cats, err := svc.Categories(ctx)
	if err != nil || len(cats) != 1 {
		t.Fatalf("Categories: %v %v", cats, err)
	}
	if _, err := svc.Categories(ctx); err != nil {
		t.Fatalf("second Categories: %v", err)
	}
	if repo.catCalls != 1 {
		t.Errorf("catCalls = %d, want 1", repo.catCalls)
	}

	brands, err := svc.Brands(ctx)
	if err != nil || len(brands) != 2 {
		t.Fatalf("Brands: %v %v", brands, err)
	}
	if _, err := svc.Brands(ctx); err != nil {
		t.Fatalf("second Brands: %v", err)
	}
	if repo.brandCalls != 1 {
		t.Errorf("brandCalls = %d, want 1", repo.brandCalls)
	}
}

func TestCatalogErrorsPropagate(t *testing.T) {
	repo := &fakeProductRepo{catErr: errors.New("boom"), brandErr: errors.New("boom")}
	svc := NewCatalogService(repo, cache.New(time.Minute, 100))
	ctx := context.Background()

	if _, err := svc.Categories(ctx); err == nil {
		t.Error("Categories should propagate error")
	}
	if _, err := svc.Brands(ctx); err == nil {
		t.Error("Brands should propagate error")
	}
}
