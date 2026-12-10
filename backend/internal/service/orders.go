package service

import (
	"context"
	"crypto/rand"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/basalt-test/tbstore/backend/internal/domain"
	"github.com/basalt-test/tbstore/backend/internal/repository"
)

const (
	MaxOrderItems     = 50
	MaxItemQuantity   = 20
	MaxCommentRunes   = 500
	MaxNameRunes      = 100
	MinNameRunes      = 2
	MaxAddressRunes   = 300
	MinAddressRunes   = 5
	MaxEmailLen       = 254
	MaxPhoneLen       = 30
	MinPhoneLen       = 5
	MaxSlugLen        = 128
	MaxOrderNumberLen = 32
)

// numberAlphabet excludes visually ambiguous characters (0/O, 1/I/L).
const numberAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"

var (
	emailRe = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)
	phoneRe = regexp.MustCompile(`^[0-9()+\-\s]+$`)
)

// OrderService creates and retrieves buyer orders.
type OrderService struct {
	orders repository.OrderRepository
	now    func() time.Time
}

// NewOrderService wires the order service.
func NewOrderService(orders repository.OrderRepository) *OrderService {
	return &OrderService{orders: orders, now: time.Now}
}

// CreateOrder validates the input, merges duplicate lines, generates an
// order number and delegates the atomic write to the repository.
func (s *OrderService) CreateOrder(ctx context.Context, input domain.OrderInput) (domain.Order, error) {
	s.normalize(&input)
	if errs := validateOrderInput(input); len(errs) > 0 {
		return domain.Order{}, &domain.ValidationError{Fields: errs}
	}
	merged, err := mergeItems(input.Items)
	if err != nil {
		return domain.Order{}, &domain.ValidationError{Fields: []domain.FieldError{
			{Field: "items", Message: err.Error()},
		}}
	}
	input.Items = merged

	number, err := s.newOrderNumber()
	if err != nil {
		return domain.Order{}, err
	}
	return s.orders.Create(ctx, number, input)
}

// GetOrder returns an order by number, scoped to the customer email.
func (s *OrderService) GetOrder(ctx context.Context, number, email string) (domain.Order, error) {
	number = strings.TrimSpace(number)
	email = strings.ToLower(strings.TrimSpace(email))
	if number == "" || utf8.RuneCountInString(number) > MaxOrderNumberLen {
		return domain.Order{}, &domain.ValidationError{Fields: []domain.FieldError{
			{Field: "number", Message: "некорректный номер заказа"},
		}}
	}
	if email == "" || len(email) > MaxEmailLen {
		return domain.Order{}, &domain.ValidationError{Fields: []domain.FieldError{
			{Field: "email", Message: "укажите email заказа"},
		}}
	}
	return s.orders.GetByNumberAndEmail(ctx, number, email)
}

func (s *OrderService) newOrderNumber() (string, error) {
	b := make([]byte, 6)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generate order number: %w", err)
	}
	var sb strings.Builder
	for _, x := range b {
		sb.WriteByte(numberAlphabet[int(x)%len(numberAlphabet)])
	}
	return "TB-" + s.now().Format("060102") + "-" + sb.String(), nil
}

// normalize trims strings and lowercases the email; validation errors
// are produced afterwards on normalised values.
func (s *OrderService) normalize(input *domain.OrderInput) {
	input.Customer.Name = strings.TrimSpace(input.Customer.Name)
	input.Customer.Email = strings.ToLower(strings.TrimSpace(input.Customer.Email))
	input.Customer.Phone = strings.TrimSpace(input.Customer.Phone)
	input.Customer.Address = strings.TrimSpace(input.Customer.Address)
	input.Comment = strings.TrimSpace(input.Comment)
	input.PaymentMethod = strings.ToLower(strings.TrimSpace(input.PaymentMethod))
	if input.PaymentMethod == "" {
		input.PaymentMethod = "card"
	}
	for i := range input.Items {
		input.Items[i].ProductSlug = strings.ToLower(strings.TrimSpace(input.Items[i].ProductSlug))
	}
}

func validateOrderInput(input domain.OrderInput) []domain.FieldError {
	var errs []domain.FieldError
	add := func(field, msg string) { errs = append(errs, domain.FieldError{Field: field, Message: msg}) }

	if n := utf8.RuneCountInString(input.Customer.Name); n < MinNameRunes || n > MaxNameRunes {
		add("customer.name", fmt.Sprintf("имя должно быть от %d до %d символов", MinNameRunes, MaxNameRunes))
	}
	if email := input.Customer.Email; email == "" || len(email) > MaxEmailLen || !emailRe.MatchString(email) {
		add("customer.email", "укажите корректный email")
	}
	if phone := input.Customer.Phone; phone != "" {
		if len(phone) < MinPhoneLen || len(phone) > MaxPhoneLen || !phoneRe.MatchString(phone) {
			add("customer.phone", "телефон содержит недопустимые символы")
		}
	}
	if n := utf8.RuneCountInString(input.Customer.Address); n < MinAddressRunes || n > MaxAddressRunes {
		add("customer.address", fmt.Sprintf("адрес должен быть от %d до %d символов", MinAddressRunes, MaxAddressRunes))
	}
	if utf8.RuneCountInString(input.Comment) > MaxCommentRunes {
		add("comment", fmt.Sprintf("комментарий не длиннее %d символов", MaxCommentRunes))
	}
	switch input.PaymentMethod {
	case "card", "cod":
	default:
		add("payment_method", "доступны только card или cod")
	}
	if len(input.Items) == 0 {
		add("items", "добавьте хотя бы один товар")
	}
	if len(input.Items) > MaxOrderItems {
		add("items", fmt.Sprintf("не более %d позиций в заказе", MaxOrderItems))
	}
	for i, it := range input.Items {
		field := fmt.Sprintf("items[%d]", i)
		if it.ProductSlug == "" || !domain.ValidSlug(it.ProductSlug) {
			add(field+".product_slug", "некорректный слаг товара")
		}
		if it.Quantity < 1 || it.Quantity > MaxItemQuantity {
			add(field+".quantity", fmt.Sprintf("количество от 1 до %d", MaxItemQuantity))
		}
	}
	return errs
}

// mergeItems collapses duplicate slugs (quantities are summed) while
// preserving first-seen order. Quantity caps are re-checked after
// merging.
func mergeItems(items []domain.OrderItemInput) ([]domain.OrderItemInput, error) {
	idxBySlug := make(map[string]int, len(items))
	merged := make([]domain.OrderItemInput, 0, len(items))
	for _, it := range items {
		if idx, ok := idxBySlug[it.ProductSlug]; ok {
			merged[idx].Quantity += it.Quantity
			if merged[idx].Quantity > MaxItemQuantity {
				return nil, fmt.Errorf("слишком много товара %s: максимум %d за позицию", it.ProductSlug, MaxItemQuantity)
			}
			continue
		}
		idxBySlug[it.ProductSlug] = len(merged)
		merged = append(merged, it)
	}
	return merged, nil
}
