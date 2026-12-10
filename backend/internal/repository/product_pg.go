package repository

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/basalt-test/tbstore/backend/internal/domain"
)

// PostgresProductRepository is the PostgreSQL-backed ProductRepository.
type PostgresProductRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresProductRepository creates a repository bound to the pool.
func NewPostgresProductRepository(pool *pgxpool.Pool) *PostgresProductRepository {
	return &PostgresProductRepository{pool: pool}
}

const productColumns = "p.id, p.slug, p.name, p.brand, p.description, c.slug AS category_slug, " +
	"p.price_cents, p.old_price_cents, p.currency, p.rating, p.reviews_count, p.stock, " +
	"p.features, p.color, p.is_new, p.created_at"

const productFrom = "FROM products p JOIN categories c ON c.id = p.category_id"

// sortSQL maps whitelisted sorts to ORDER BY fragments. User input
// never reaches SQL directly: unknown sorts fall back to newest.
var sortSQL = map[domain.Sort]string{
	domain.SortNewest:    "p.created_at DESC, p.id DESC",
	domain.SortPriceAsc:  "p.price_cents ASC, p.id ASC",
	domain.SortPriceDesc: "p.price_cents DESC, p.id ASC",
	domain.SortRating:    "p.rating DESC, p.reviews_count DESC, p.id ASC",
	domain.SortPopular:   "p.reviews_count DESC, p.rating DESC, p.id ASC",
}

type productRow struct {
	ID            int64
	Slug          string
	Name          string
	Brand         string
	Description   string
	CategorySlug  string
	PriceCents    int64
	OldPriceCents *int64
	Currency      string
	Rating        float64
	ReviewsCount  int
	Stock         int
	Features      []string
	Color         string
	IsNew         bool
	CreatedAt     time.Time
}

func (r productRow) toDomain() domain.Product {
	return domain.Product{
		ID:            r.ID,
		Slug:          r.Slug,
		Name:          r.Name,
		Brand:         r.Brand,
		Description:   r.Description,
		CategorySlug:  r.CategorySlug,
		PriceCents:    r.PriceCents,
		OldPriceCents: r.OldPriceCents,
		Currency:      r.Currency,
		Rating:        r.Rating,
		ReviewsCount:  r.ReviewsCount,
		Stock:         r.Stock,
		Features:      r.Features,
		Color:         r.Color,
		IsNew:         r.IsNew,
		CreatedAt:     r.CreatedAt,
	}
}

func scanProduct(row pgx.Row) (domain.Product, error) {
	var r productRow
	err := row.Scan(
		&r.ID, &r.Slug, &r.Name, &r.Brand, &r.Description, &r.CategorySlug,
		&r.PriceCents, &r.OldPriceCents, &r.Currency, &r.Rating, &r.ReviewsCount,
		&r.Stock, &r.Features, &r.Color, &r.IsNew, &r.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Product{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Product{}, fmt.Errorf("scan product: %w", err)
	}
	return r.toDomain(), nil
}

// likePattern escapes LIKE/ILIKE wildcards so user input is matched
// literally.
func likePattern(q string) string {
	q = strings.ReplaceAll(q, `\`, `\\`)
	q = strings.ReplaceAll(q, `%`, `\%`)
	q = strings.ReplaceAll(q, `_`, `\_`)
	return "%" + q + "%"
}

// buildProductWhere assembles parameterised WHERE conditions. It
// returns the clause (empty when no filters apply) and the ordered
// argument list matching $1..$n placeholders.
func buildProductWhere(q domain.ProductQuery) (string, []any) {
	var conds []string
	var args []any
	next := func() string {
		return "$" + strconv.Itoa(len(args)+1)
	}
	add := func(cond string, vals ...any) {
		conds = append(conds, cond)
		args = append(args, vals...)
	}

	if q.Category != "" {
		add("c.slug = "+next(), q.Category)
	}
	if q.Search != "" {
		n := next()
		add(fmt.Sprintf("(p.name ILIKE %s OR p.brand ILIKE %s OR p.description ILIKE %s)", n, n, n),
			likePattern(q.Search))
	}
	if len(q.Brands) > 0 {
		// Бренды в БД — отображаемые имена в разном регистре («DentPro»),
		// а нормализация запроса приводит их к нижнему регистру для дедупа
		// и ключа кеша. Сравниваем без учёта регистра.
		add("lower(p.brand) = ANY("+next()+")", q.Brands)
	}
	if q.MinPriceCents != nil {
		add("p.price_cents >= "+next(), *q.MinPriceCents)
	}
	if q.MaxPriceCents != nil {
		add("p.price_cents <= "+next(), *q.MaxPriceCents)
	}
	if q.InStockOnly {
		conds = append(conds, "p.stock > 0")
	}

	where := ""
	if len(conds) > 0 {
		where = " WHERE " + strings.Join(conds, " AND ")
	}
	return where, args
}

// List implements repository.ProductRepository.
func (r *PostgresProductRepository) List(ctx context.Context, q domain.ProductQuery) (domain.ProductList, error) {
	where, args := buildProductWhere(q)

	orderBy := sortSQL[q.Sort]
	if orderBy == "" {
		orderBy = sortSQL[domain.SortNewest]
	}

	var total int
	countSQL := "SELECT COUNT(*) " + productFrom + where
	if err := r.pool.QueryRow(ctx, countSQL, args...).Scan(&total); err != nil {
		return domain.ProductList{}, fmt.Errorf("count products: %w", err)
	}

	limitPlaceholder := "$" + strconv.Itoa(len(args)+1)
	offsetPlaceholder := "$" + strconv.Itoa(len(args)+2)
	listSQL := fmt.Sprintf("SELECT %s %s%s ORDER BY %s LIMIT %s OFFSET %s",
		productColumns, productFrom, where, orderBy, limitPlaceholder, offsetPlaceholder)
	listArgs := append(append([]any{}, args...), q.PageSize, (q.Page-1)*q.PageSize)

	rows, err := r.pool.Query(ctx, listSQL, listArgs...)
	if err != nil {
		return domain.ProductList{}, fmt.Errorf("query products: %w", err)
	}
	defer rows.Close()

	items := make([]domain.Product, 0)
	for rows.Next() {
		p, err := scanProduct(rows)
		if err != nil {
			return domain.ProductList{}, err
		}
		items = append(items, p)
	}
	if err := rows.Err(); err != nil {
		return domain.ProductList{}, fmt.Errorf("iterate products: %w", err)
	}

	totalPages := 0
	if q.PageSize > 0 {
		totalPages = (total + q.PageSize - 1) / q.PageSize
	}
	return domain.ProductList{
		Items:      items,
		Total:      total,
		Page:       q.Page,
		PageSize:   q.PageSize,
		TotalPages: totalPages,
	}, nil
}

// GetBySlug implements repository.ProductRepository.
func (r *PostgresProductRepository) GetBySlug(ctx context.Context, slug string) (domain.Product, error) {
	sql := "SELECT " + productColumns + " " + productFrom + " WHERE p.slug = $1"
	return scanProduct(r.pool.QueryRow(ctx, sql, slug))
}

// ListCategories implements repository.ProductRepository.
func (r *PostgresProductRepository) ListCategories(ctx context.Context) ([]domain.Category, error) {
	rows, err := r.pool.Query(ctx,
		"SELECT id, slug, name, description, position FROM categories ORDER BY position, id")
	if err != nil {
		return nil, fmt.Errorf("query categories: %w", err)
	}
	defer rows.Close()

	cats := make([]domain.Category, 0)
	for rows.Next() {
		var c domain.Category
		if err := rows.Scan(&c.ID, &c.Slug, &c.Name, &c.Description, &c.Position); err != nil {
			return nil, fmt.Errorf("scan category: %w", err)
		}
		cats = append(cats, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate categories: %w", err)
	}
	return cats, nil
}

// ListBrands implements repository.ProductRepository.
func (r *PostgresProductRepository) ListBrands(ctx context.Context) ([]string, error) {
	rows, err := r.pool.Query(ctx, "SELECT DISTINCT brand FROM products ORDER BY 1")
	if err != nil {
		return nil, fmt.Errorf("query brands: %w", err)
	}
	defer rows.Close()

	brands := make([]string, 0)
	for rows.Next() {
		var b string
		if err := rows.Scan(&b); err != nil {
			return nil, fmt.Errorf("scan brand: %w", err)
		}
		brands = append(brands, b)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate brands: %w", err)
	}
	return brands, nil
}
