// Package service holds the business logic between the transport and
// repository layers: catalogue queries with normalisation, caching and
// single-flight de-duplication, and order creation with validation.
package service

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"golang.org/x/sync/singleflight"

	"github.com/basalt-test/tbstore/backend/internal/cache"
	"github.com/basalt-test/tbstore/backend/internal/domain"
	"github.com/basalt-test/tbstore/backend/internal/repository"
)

// MaxSearchRunes caps the search query length.
const MaxSearchRunes = 100

// CatalogService serves catalogue reads through an in-process cache.
type CatalogService struct {
	products repository.ProductRepository
	cache    *cache.Cache
	sf       singleflight.Group
}

// NewCatalogService wires the catalogue service.
func NewCatalogService(products repository.ProductRepository, c *cache.Cache) *CatalogService {
	return &CatalogService{products: products, cache: c}
}

// ListProducts returns a normalised, cached page of products.
func (s *CatalogService) ListProducts(ctx context.Context, q domain.ProductQuery) (domain.ProductList, error) {
	q = NormalizeQuery(q)
	key := "products:" + productCacheKey(q)
	if v, ok := s.cache.Get(key); ok {
		return v.(domain.ProductList), nil
	}
	// singleflight collapses concurrent cache misses into one DB query.
	v, err, _ := s.sf.Do(key, func() (any, error) {
		return s.products.List(ctx, q)
	})
	if err != nil {
		return domain.ProductList{}, err
	}
	list := v.(domain.ProductList)
	s.cache.Set(key, list)
	return list, nil
}

// GetProduct returns a single product by slug, cached.
func (s *CatalogService) GetProduct(ctx context.Context, slug string) (domain.Product, error) {
	slug = strings.ToLower(strings.TrimSpace(slug))
	key := "product:" + slug
	if v, ok := s.cache.Get(key); ok {
		return v.(domain.Product), nil
	}
	v, err, _ := s.sf.Do(key, func() (any, error) {
		return s.products.GetBySlug(ctx, slug)
	})
	if err != nil {
		return domain.Product{}, err
	}
	p := v.(domain.Product)
	s.cache.Set(key, p)
	return p, nil
}

// Categories returns all categories, cached.
func (s *CatalogService) Categories(ctx context.Context) ([]domain.Category, error) {
	const key = "categories"
	if v, ok := s.cache.Get(key); ok {
		return v.([]domain.Category), nil
	}
	v, err, _ := s.sf.Do(key, func() (any, error) {
		return s.products.ListCategories(ctx)
	})
	if err != nil {
		return nil, err
	}
	cats := v.([]domain.Category)
	s.cache.Set(key, cats)
	return cats, nil
}

// Brands returns distinct brand names, cached.
func (s *CatalogService) Brands(ctx context.Context) ([]string, error) {
	const key = "brands"
	if v, ok := s.cache.Get(key); ok {
		return v.([]string), nil
	}
	v, err, _ := s.sf.Do(key, func() (any, error) {
		return s.products.ListBrands(ctx)
	})
	if err != nil {
		return nil, err
	}
	brands := v.([]string)
	s.cache.Set(key, brands)
	return brands, nil
}

// NormalizeQuery clamps and sanitises a catalogue query so that cache
// keys are canonical and pagination is always sane.
func NormalizeQuery(q domain.ProductQuery) domain.ProductQuery {
	q.Search = strings.TrimSpace(q.Search)
	if utf8.RuneCountInString(q.Search) > MaxSearchRunes {
		runes := []rune(q.Search)[:MaxSearchRunes]
		q.Search = string(runes)
	}
	q.Category = strings.ToLower(strings.TrimSpace(q.Category))

	brands := make([]string, 0, len(q.Brands))
	seen := make(map[string]struct{}, len(q.Brands))
	for _, b := range q.Brands {
		b = strings.ToLower(strings.TrimSpace(b))
		if b == "" {
			continue
		}
		if _, dup := seen[b]; dup {
			continue
		}
		seen[b] = struct{}{}
		brands = append(brands, b)
	}
	q.Brands = brands

	if _, ok := domain.ParseSort(string(q.Sort)); !ok {
		q.Sort = domain.DefaultSort
	}
	if q.Page < 1 {
		q.Page = 1
	}
	if q.PageSize < 1 || q.PageSize > domain.MaxPerPage {
		q.PageSize = domain.DefaultPerPage
	}
	if q.MinPriceCents != nil && q.MaxPriceCents != nil && *q.MinPriceCents > *q.MaxPriceCents {
		q.MinPriceCents, q.MaxPriceCents = q.MaxPriceCents, q.MinPriceCents
	}
	return q
}

func productCacheKey(q domain.ProductQuery) string {
	minPrice, maxPrice := "-", "-"
	if q.MinPriceCents != nil {
		minPrice = fmt.Sprint(*q.MinPriceCents)
	}
	if q.MaxPriceCents != nil {
		maxPrice = fmt.Sprint(*q.MaxPriceCents)
	}
	inStock := "0"
	if q.InStockOnly {
		inStock = "1"
	}
	return fmt.Sprintf("%s|%s|%s|%s|%s|%s|%s|%d|%d",
		q.Category, q.Search, strings.Join(q.Brands, ","),
		minPrice, maxPrice, inStock, q.Sort, q.Page, q.PageSize)
}
