// Package repository contains the storage layer: embedded SQL
// migrations and PostgreSQL-backed implementations of the repository
// interfaces used by the service layer.
package repository

import (
	"context"

	"github.com/basalt-test/tbstore/backend/internal/domain"
)

// ProductRepository reads catalogue data.
type ProductRepository interface {
	// List returns a filtered, sorted, paginated page of products.
	List(ctx context.Context, q domain.ProductQuery) (domain.ProductList, error)
	// GetBySlug returns a single product; domain.ErrNotFound if absent.
	GetBySlug(ctx context.Context, slug string) (domain.Product, error)
	// ListCategories returns all categories ordered by display position.
	ListCategories(ctx context.Context) ([]domain.Category, error)
	// ListBrands returns distinct brand names ordered alphabetically.
	ListBrands(ctx context.Context) ([]string, error)
}

// OrderRepository persists buyer orders.
type OrderRepository interface {
	// Create stores an order atomically: it locks the referenced
	// products, decrements stock and snapshots prices. Returns
	// domain.OutOfStockError or domain.ErrNotFound on failure.
	Create(ctx context.Context, number string, input domain.OrderInput) (domain.Order, error)
	// GetByNumberAndEmail returns an order; domain.ErrNotFound if no
	// order with that number exists for the given email.
	GetByNumberAndEmail(ctx context.Context, number, email string) (domain.Order, error)
}
