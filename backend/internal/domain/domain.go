// Package domain holds the core model of the toothbrush store:
// catalog entities, orders and domain errors. It has no dependencies
// on transport or storage layers.
package domain

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
)

// Category is a catalog category ("Электрические щётки", ...).
type Category struct {
	ID          int64  `json:"id"`
	Slug        string `json:"slug"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Position    int    `json:"position"`
}

// Sort is a whitelisted catalogue ordering.
type Sort string

const (
	SortNewest     Sort = "newest"
	SortPriceAsc   Sort = "price_asc"
	SortPriceDesc  Sort = "price_desc"
	SortRating     Sort = "rating"
	SortPopular    Sort = "popular"
	DefaultSort         = SortNewest
	DefaultPerPage      = 12
	MaxPerPage          = 48
)

// ParseSort validates a sort value coming from the transport layer.
func ParseSort(s string) (Sort, bool) {
	switch Sort(s) {
	case SortNewest, SortPriceAsc, SortPriceDesc, SortRating, SortPopular:
		return Sort(s), true
	default:
		return "", false
	}
}

var slugRe = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

// ValidSlug reports whether s is a well-formed slug (product, category).
func ValidSlug(s string) bool {
	return len(s) <= 128 && slugRe.MatchString(s)
}

// Product is a toothbrush SKU. Prices are stored in minor units (kopecks)
// to avoid floating point rounding issues.
type Product struct {
	ID            int64     `json:"id"`
	Slug          string    `json:"slug"`
	Name          string    `json:"name"`
	Brand         string    `json:"brand"`
	Description   string    `json:"description"`
	CategorySlug  string    `json:"category_slug"`
	PriceCents    int64     `json:"price_cents"`
	OldPriceCents *int64    `json:"old_price_cents"`
	Currency      string    `json:"currency"`
	Rating        float64   `json:"rating"`
	ReviewsCount  int       `json:"reviews_count"`
	Stock         int       `json:"stock"`
	Features      []string  `json:"features"`
	Color         string    `json:"color"` // accent color for the SVG illustration
	IsNew         bool      `json:"is_new"`
	CreatedAt     time.Time `json:"created_at"`
}

// InStock reports whether the product can be purchased right now.
func (p Product) InStock() bool { return p.Stock > 0 }

// ProductQuery is a normalized catalogue query.
type ProductQuery struct {
	Category      string
	Search        string
	Brands        []string
	MinPriceCents *int64
	MaxPriceCents *int64
	InStockOnly   bool
	Sort          Sort
	Page          int
	PageSize      int
}

// ProductList is a page of products with pagination metadata.
type ProductList struct {
	Items      []Product `json:"items"`
	Total      int       `json:"total"`
	Page       int       `json:"page"`
	PageSize   int       `json:"page_size"`
	TotalPages int       `json:"total_pages"`
}

// OrderStatus lifecycle of a buyer order.
type OrderStatus string

const (
	OrderStatusNew       OrderStatus = "new"
	OrderStatusConfirmed OrderStatus = "confirmed"
	OrderStatusCancelled OrderStatus = "cancelled"
)

// Customer is the buyer contact info.
type Customer struct {
	Name    string `json:"name"`
	Email   string `json:"email"`
	Phone   string `json:"phone"`
	Address string `json:"address"`
}

// OrderItem is a purchased line with price/name snapshots taken
// at the moment of purchase.
type OrderItem struct {
	ProductSlug   string `json:"product_slug"`
	Name          string `json:"name"`
	PriceCents    int64  `json:"price_cents"`
	Quantity      int    `json:"quantity"`
	SubtotalCents int64  `json:"subtotal_cents"`
}

// Order is a buyer order.
type Order struct {
	ID            int64       `json:"id"`
	Number        string      `json:"number"`
	Status        OrderStatus `json:"status"`
	Customer      Customer    `json:"customer"`
	Comment       string      `json:"comment"`
	PaymentMethod string      `json:"payment_method"`
	Items         []OrderItem `json:"items"`
	TotalCents    int64       `json:"total_cents"`
	CreatedAt     time.Time   `json:"created_at"`
}

// OrderInput is the buyer-supplied order request. Prices are always
// resolved server-side from the database, never from the client.
type OrderInput struct {
	Customer      Customer         `json:"customer"`
	Comment       string           `json:"comment"`
	PaymentMethod string           `json:"payment_method"`
	Items         []OrderItemInput `json:"items"`
}

// OrderItemInput references a product by slug.
type OrderItemInput struct {
	ProductSlug string `json:"product_slug"`
	Quantity    int    `json:"quantity"`
}

// ErrNotFound is returned when an entity does not exist.
var ErrNotFound = errors.New("not found")

// FieldError describes a single invalid request field.
type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// ValidationError aggregates field errors (maps to HTTP 400).
type ValidationError struct {
	Fields []FieldError `json:"fields"`
}

func (e *ValidationError) Error() string {
	parts := make([]string, 0, len(e.Fields))
	for _, f := range e.Fields {
		parts = append(parts, f.Field+": "+f.Message)
	}
	return "validation failed: " + strings.Join(parts, "; ")
}

// OutOfStockError signals that stock is insufficient for an order line
// (maps to HTTP 409).
type OutOfStockError struct {
	ProductSlug string
	Requested   int
	Available   int
}

func (e *OutOfStockError) Error() string {
	return fmt.Sprintf("product %q: requested %d, available %d", e.ProductSlug, e.Requested, e.Available)
}
