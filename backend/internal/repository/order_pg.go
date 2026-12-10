package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/basalt-test/tbstore/backend/internal/domain"
)

// PostgresOrderRepository is the PostgreSQL-backed OrderRepository.
type PostgresOrderRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresOrderRepository creates a repository bound to the pool.
func NewPostgresOrderRepository(pool *pgxpool.Pool) *PostgresOrderRepository {
	return &PostgresOrderRepository{pool: pool}
}

// Create stores the order in a single transaction:
//  1. each product row is locked (SELECT ... FOR UPDATE);
//  2. stock is decremented atomically with a WHERE stock >= qty guard;
//  3. prices and names are snapshotted into order_items;
//  4. the order header is inserted with the server-computed total.
//
// On any failure the transaction is rolled back, so stock and orders
// never diverge.
func (r *PostgresOrderRepository) Create(ctx context.Context, number string, input domain.OrderInput) (domain.Order, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.Order{}, fmt.Errorf("begin order tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }() // no-op after Commit

	productIDs := make([]int64, 0, len(input.Items))
	items := make([]domain.OrderItem, 0, len(input.Items))
	var total int64

	for _, in := range input.Items {
		var (
			id         int64
			name       string
			priceCents int64
			stock      int
		)
		err := tx.QueryRow(ctx,
			`SELECT id, name, price_cents, stock FROM products WHERE slug = $1 FOR UPDATE`,
			in.ProductSlug).Scan(&id, &name, &priceCents, &stock)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Order{}, fmt.Errorf("%w: product %q", domain.ErrNotFound, in.ProductSlug)
		}
		if err != nil {
			return domain.Order{}, fmt.Errorf("lock product %q: %w", in.ProductSlug, err)
		}
		if stock < in.Quantity {
			return domain.Order{}, &domain.OutOfStockError{
				ProductSlug: in.ProductSlug,
				Requested:   in.Quantity,
				Available:   stock,
			}
		}

		tag, err := tx.Exec(ctx,
			`UPDATE products SET stock = stock - $1, updated_at = now() WHERE id = $2 AND stock >= $1`,
			in.Quantity, id)
		if err != nil {
			return domain.Order{}, fmt.Errorf("decrement stock %q: %w", in.ProductSlug, err)
		}
		if tag.RowsAffected() == 0 {
			// Lost the race against a concurrent buyer.
			return domain.Order{}, &domain.OutOfStockError{
				ProductSlug: in.ProductSlug,
				Requested:   in.Quantity,
				Available:   stock - in.Quantity + 1,
			}
		}

		subtotal := priceCents * int64(in.Quantity)
		total += subtotal
		productIDs = append(productIDs, id)
		items = append(items, domain.OrderItem{
			ProductSlug:   in.ProductSlug,
			Name:          name,
			PriceCents:    priceCents,
			Quantity:      in.Quantity,
			SubtotalCents: subtotal,
		})
	}

	var orderID int64
	var createdAt time.Time
	err = tx.QueryRow(ctx,
		`INSERT INTO orders (number, status, customer_name, customer_email, customer_phone,
		                    address, comment, payment_method, total_cents)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		 RETURNING id, created_at`,
		number, string(domain.OrderStatusNew),
		input.Customer.Name, input.Customer.Email, input.Customer.Phone,
		input.Customer.Address, input.Comment, input.PaymentMethod, total,
	).Scan(&orderID, &createdAt)
	if err != nil {
		return domain.Order{}, fmt.Errorf("insert order: %w", err)
	}

	for i, it := range items {
		_, err := tx.Exec(ctx,
			`INSERT INTO order_items (order_id, product_id, product_slug, name, price_cents, quantity)
			 VALUES ($1, $2, $3, $4, $5, $6)`,
			orderID, productIDs[i], it.ProductSlug, it.Name, it.PriceCents, it.Quantity)
		if err != nil {
			return domain.Order{}, fmt.Errorf("insert order item %q: %w", it.ProductSlug, err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.Order{}, fmt.Errorf("commit order: %w", err)
	}

	return domain.Order{
		ID:            orderID,
		Number:        number,
		Status:        domain.OrderStatusNew,
		Customer:      input.Customer,
		Comment:       input.Comment,
		PaymentMethod: input.PaymentMethod,
		Items:         items,
		TotalCents:    total,
		CreatedAt:     createdAt,
	}, nil
}

const orderColumns = `id, number, status, customer_name, customer_email, customer_phone,
	address, comment, payment_method, total_cents, created_at`

// GetByNumberAndEmail implements repository.OrderRepository. The email
// acts as a second factor so order numbers cannot be enumerated.
func (r *PostgresOrderRepository) GetByNumberAndEmail(ctx context.Context, number, email string) (domain.Order, error) {
	var (
		o      domain.Order
		status string
	)
	err := r.pool.QueryRow(ctx,
		`SELECT `+orderColumns+` FROM orders WHERE number = $1 AND customer_email = $2`,
		number, email,
	).Scan(&o.ID, &o.Number, &status, &o.Customer.Name, &o.Customer.Email, &o.Customer.Phone,
		&o.Customer.Address, &o.Comment, &o.PaymentMethod, &o.TotalCents, &o.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Order{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Order{}, fmt.Errorf("query order: %w", err)
	}
	o.Status = domain.OrderStatus(status)

	rows, err := r.pool.Query(ctx,
		`SELECT product_slug, name, price_cents, quantity, price_cents * quantity AS subtotal_cents
		 FROM order_items WHERE order_id = $1 ORDER BY id`, o.ID)
	if err != nil {
		return domain.Order{}, fmt.Errorf("query order items: %w", err)
	}
	defer rows.Close()

	o.Items = make([]domain.OrderItem, 0)
	for rows.Next() {
		var it domain.OrderItem
		if err := rows.Scan(&it.ProductSlug, &it.Name, &it.PriceCents, &it.Quantity, &it.SubtotalCents); err != nil {
			return domain.Order{}, fmt.Errorf("scan order item: %w", err)
		}
		o.Items = append(o.Items, it)
	}
	if err := rows.Err(); err != nil {
		return domain.Order{}, fmt.Errorf("iterate order items: %w", err)
	}
	return o, nil
}
