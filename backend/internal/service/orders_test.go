package service

import (
	"context"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/basalt-test/tbstore/backend/internal/domain"
)

var orderNumberRe = regexp.MustCompile(`^TB-\d{6}-[A-HJ-NP-Z2-9]{6}$`)

type fakeOrderRepo struct {
	createFunc func(ctx context.Context, number string, input domain.OrderInput) (domain.Order, error)
	calls      int
	number     string
	input      domain.OrderInput

	getFunc  func(ctx context.Context, number, email string) (domain.Order, error)
	getCalls int
	gotNum   string
	gotEmail string
}

func (f *fakeOrderRepo) Create(ctx context.Context, number string, input domain.OrderInput) (domain.Order, error) {
	f.calls++
	f.number = number
	f.input = input
	if f.createFunc != nil {
		return f.createFunc(ctx, number, input)
	}
	return domain.Order{Number: number, Items: itemsToOrderItems(input.Items)}, nil
}

func (f *fakeOrderRepo) GetByNumberAndEmail(ctx context.Context, number, email string) (domain.Order, error) {
	f.getCalls++
	f.gotNum = number
	f.gotEmail = email
	if f.getFunc != nil {
		return f.getFunc(ctx, number, email)
	}
	return domain.Order{Number: number}, nil
}

// itemsToOrderItems is a tiny test helper mapping input lines to order
// lines so the fake can return a non-empty order.
func itemsToOrderItems(items []domain.OrderItemInput) []domain.OrderItem {
	out := make([]domain.OrderItem, 0, len(items))
	for _, it := range items {
		out = append(out, domain.OrderItem{ProductSlug: it.ProductSlug, Quantity: it.Quantity})
	}
	return out
}

func fixedClock() func() time.Time {
	frozen := time.Date(2026, 12, 10, 15, 4, 5, 0, time.UTC)
	return func() time.Time { return frozen }
}

func validInput() domain.OrderInput {
	return domain.OrderInput{
		Customer: domain.Customer{
			Name:    "Иван Иванов",
			Email:   "ivan@example.com",
			Phone:   "+7 (999) 123-45-67",
			Address: "Москва, ул. Ленина, д. 1, кв. 10",
		},
		PaymentMethod: "card",
		Items: []domain.OrderItemInput{
			{ProductSlug: "vibrato-pulse-4000", Quantity: 1},
		},
	}
}

func newOrderTestService() (*OrderService, *fakeOrderRepo) {
	repo := &fakeOrderRepo{}
	svc := NewOrderService(repo)
	svc.now = fixedClock()
	return svc, repo
}

func fieldNames(err error) []string {
	var verr *domain.ValidationError
	if !asValidationError(err, &verr) {
		return nil
	}
	names := make([]string, 0, len(verr.Fields))
	for _, f := range verr.Fields {
		names = append(names, f.Field)
	}
	return names
}

func asValidationError(err error, target **domain.ValidationError) bool {
	verr, ok := err.(*domain.ValidationError)
	if ok {
		*target = verr
	}
	return ok
}

func containsField(names []string, field string) bool {
	for _, n := range names {
		if n == field {
			return true
		}
	}
	return false
}

func TestCreateOrderHappyPath(t *testing.T) {
	svc, repo := newOrderTestService()
	input := domain.OrderInput{
		Customer: domain.Customer{
			Name:    "  Иван Иванов  ",
			Email:   " IVAN@Example.COM ",
			Phone:   "+7 (999) 123-45-67",
			Address: "Москва, ул. Ленина, д. 1",
		},
		// empty payment defaults to card
		Items: []domain.OrderItemInput{
			{ProductSlug: " Vibrato-Pulse-4000 ", Quantity: 2},
		},
	}

	order, err := svc.CreateOrder(context.Background(), input)
	if err != nil {
		t.Fatalf("CreateOrder: %v", err)
	}
	if order.Number == "" {
		t.Fatal("order number must be set")
	}
	if repo.calls != 1 {
		t.Fatalf("repo calls = %d, want 1", repo.calls)
	}
	if !orderNumberRe.MatchString(repo.number) {
		t.Errorf("number %q does not match %v", repo.number, orderNumberRe)
	}
	if !strings.HasPrefix(repo.number, "TB-261210-") {
		t.Errorf("number %q should embed frozen date 261210", repo.number)
	}
	// normalization reached the repo
	if repo.input.Customer.Email != "ivan@example.com" {
		t.Errorf("email = %q, want lowercased", repo.input.Customer.Email)
	}
	if repo.input.Customer.Name != "Иван Иванов" {
		t.Errorf("name = %q, want trimmed", repo.input.Customer.Name)
	}
	if repo.input.PaymentMethod != "card" {
		t.Errorf("payment = %q, want card", repo.input.PaymentMethod)
	}
	if len(repo.input.Items) != 1 || repo.input.Items[0].ProductSlug != "vibrato-pulse-4000" {
		t.Errorf("items = %+v, want lowercased slug", repo.input.Items)
	}
}

func TestCreateOrderMergesDuplicates(t *testing.T) {
	svc, repo := newOrderTestService()
	input := validInput()
	input.Items = []domain.OrderItemInput{
		{ProductSlug: "a-brush", Quantity: 2},
		{ProductSlug: "b-brush", Quantity: 1},
		{ProductSlug: "a-brush", Quantity: 3},
	}
	if _, err := svc.CreateOrder(context.Background(), input); err != nil {
		t.Fatalf("CreateOrder: %v", err)
	}
	items := repo.input.Items
	if len(items) != 2 {
		t.Fatalf("merged items = %+v, want 2 lines", items)
	}
	if items[0].ProductSlug != "a-brush" || items[0].Quantity != 5 {
		t.Errorf("first line = %+v, want a-brush x5", items[0])
	}
	if items[1].ProductSlug != "b-brush" || items[1].Quantity != 1 {
		t.Errorf("second line = %+v, want b-brush x1", items[1])
	}
}

func TestCreateOrderMergedQuantityExceedsMax(t *testing.T) {
	svc, _ := newOrderTestService()
	input := validInput()
	input.Items = []domain.OrderItemInput{
		{ProductSlug: "a-brush", Quantity: MaxItemQuantity},
		{ProductSlug: "a-brush", Quantity: 5},
	}
	_, err := svc.CreateOrder(context.Background(), input)
	names := fieldNames(err)
	if !containsField(names, "items") {
		t.Fatalf("fields = %v, want items error", names)
	}
}

func TestCreateOrderValidation(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(in *domain.OrderInput)
		fields []string
	}{
		{"empty name", func(in *domain.OrderInput) { in.Customer.Name = "" }, []string{"customer.name"}},
		{"short name", func(in *domain.OrderInput) { in.Customer.Name = "И" }, []string{"customer.name"}},
		{"long name", func(in *domain.OrderInput) { in.Customer.Name = strings.Repeat("а", MaxNameRunes+1) }, []string{"customer.name"}},
		{"empty email", func(in *domain.OrderInput) { in.Customer.Email = "" }, []string{"customer.email"}},
		{"email without domain dot", func(in *domain.OrderInput) { in.Customer.Email = "foo@bar" }, []string{"customer.email"}},
		{"email too long", func(in *domain.OrderInput) { in.Customer.Email = strings.Repeat("a", MaxEmailLen) + "@x.com" }, []string{"customer.email"}},
		{"short phone", func(in *domain.OrderInput) { in.Customer.Phone = "1234" }, []string{"customer.phone"}},
		{"phone with letters", func(in *domain.OrderInput) { in.Customer.Phone = "abc-def" }, []string{"customer.phone"}},
		{"short address", func(in *domain.OrderInput) { in.Customer.Address = "abc" }, []string{"customer.address"}},
		{"long comment", func(in *domain.OrderInput) { in.Comment = strings.Repeat("x", MaxCommentRunes+1) }, []string{"comment"}},
		{"bad payment method", func(in *domain.OrderInput) { in.PaymentMethod = "bitcoin" }, []string{"payment_method"}},
		{"empty items", func(in *domain.OrderInput) { in.Items = nil }, []string{"items"}},
		{
			"too many items",
			func(in *domain.OrderInput) {
				in.Items = make([]domain.OrderItemInput, 0, MaxOrderItems+1)
				for i := 0; i <= MaxOrderItems; i++ {
					in.Items = append(in.Items, domain.OrderItemInput{ProductSlug: "brush-" + string(rune('a'+i%26)) + string(rune('a'+i/26)), Quantity: 1})
				}
			},
			[]string{"items"},
		},
		{"bad slug", func(in *domain.OrderInput) { in.Items[0].ProductSlug = "BAD SLUG" }, []string{"items[0].product_slug"}},
		{"empty slug", func(in *domain.OrderInput) { in.Items[0].ProductSlug = "" }, []string{"items[0].product_slug"}},
		{"zero quantity", func(in *domain.OrderInput) { in.Items[0].Quantity = 0 }, []string{"items[0].quantity"}},
		{"huge quantity", func(in *domain.OrderInput) { in.Items[0].Quantity = MaxItemQuantity + 1 }, []string{"items[0].quantity"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc, repo := newOrderTestService()
			in := validInput()
			tc.mutate(&in)
			_, err := svc.CreateOrder(context.Background(), in)
			names := fieldNames(err)
			for _, f := range tc.fields {
				if !containsField(names, f) {
					t.Errorf("fields = %v, want to contain %q (err=%v)", names, f, err)
				}
			}
			if repo.calls != 0 {
				t.Errorf("repo must not be called on validation error, calls = %d", repo.calls)
			}
		})
	}
}

func TestCreateOrderAcceptsValidVariants(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(in *domain.OrderInput)
	}{
		{"cod payment uppercase", func(in *domain.OrderInput) { in.PaymentMethod = "COD" }},
		{"phone empty is allowed", func(in *domain.OrderInput) { in.Customer.Phone = "" }},
		{"comment within limit", func(in *domain.OrderInput) { in.Comment = strings.Repeat("x", MaxCommentRunes) }},
		{"max quantity", func(in *domain.OrderInput) { in.Items[0].Quantity = MaxItemQuantity }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc, repo := newOrderTestService()
			in := validInput()
			tc.mutate(&in)
			if _, err := svc.CreateOrder(context.Background(), in); err != nil {
				t.Fatalf("CreateOrder: %v (fields=%v)", err, fieldNames(err))
			}
			if repo.calls != 1 {
				t.Errorf("repo calls = %d, want 1", repo.calls)
			}
		})
	}
}

func TestCreateOrderPropagatesRepoError(t *testing.T) {
	repo := &fakeOrderRepo{
		createFunc: func(ctx context.Context, number string, input domain.OrderInput) (domain.Order, error) {
			return domain.Order{}, &domain.OutOfStockError{ProductSlug: "a-brush", Requested: 5, Available: 2}
		},
	}
	svc := NewOrderService(repo)
	in := validInput()
	in.Items[0] = domain.OrderItemInput{ProductSlug: "a-brush", Quantity: 5}
	_, err := svc.CreateOrder(context.Background(), in)
	var oos *domain.OutOfStockError
	if !asOutOfStock(err, &oos) {
		t.Fatalf("err = %v, want OutOfStockError", err)
	}
}

func asOutOfStock(err error, target **domain.OutOfStockError) bool {
	oos, ok := err.(*domain.OutOfStockError)
	if ok {
		*target = oos
	}
	return ok
}

func TestGetOrderValidation(t *testing.T) {
	svc, repo := newOrderTestService()
	ctx := context.Background()

	if _, err := svc.GetOrder(ctx, "", "a@b.c"); !containsField(fieldNames(err), "number") {
		t.Errorf("empty number should fail validation, err=%v", err)
	}
	if _, err := svc.GetOrder(ctx, strings.Repeat("X", MaxOrderNumberLen+1), "a@b.c"); !containsField(fieldNames(err), "number") {
		t.Errorf("too long number should fail validation, err=%v", err)
	}
	if _, err := svc.GetOrder(ctx, "TB-261210-ABCDEF", ""); !containsField(fieldNames(err), "email") {
		t.Errorf("empty email should fail validation, err=%v", err)
	}
	if repo.getCalls != 0 {
		t.Errorf("repo must not be called, calls=%d", repo.getCalls)
	}
}

func TestGetOrderNormalizesAndDelegates(t *testing.T) {
	svc, repo := newOrderTestService()
	if _, err := svc.GetOrder(context.Background(), " TB-261210-ABCDEF ", " IVAN@Example.COM "); err != nil {
		t.Fatalf("GetOrder: %v", err)
	}
	if repo.gotNum != "TB-261210-ABCDEF" {
		t.Errorf("number = %q", repo.gotNum)
	}
	if repo.gotEmail != "ivan@example.com" {
		t.Errorf("email = %q, want lowercased", repo.gotEmail)
	}
}

func TestNewOrderNumberUniqueAndWellFormatted(t *testing.T) {
	svc, _ := newOrderTestService()
	seen := make(map[string]struct{}, 500)
	for i := 0; i < 500; i++ {
		n, err := svc.newOrderNumber()
		if err != nil {
			t.Fatalf("newOrderNumber: %v", err)
		}
		if !orderNumberRe.MatchString(n) {
			t.Fatalf("number %q does not match %v", n, orderNumberRe)
		}
		if _, dup := seen[n]; dup {
			t.Fatalf("duplicate number %q generated", n)
		}
		seen[n] = struct{}{}
	}
}

func TestMergeItems(t *testing.T) {
	merged, err := mergeItems([]domain.OrderItemInput{
		{ProductSlug: "x", Quantity: 1},
		{ProductSlug: "y", Quantity: 2},
		{ProductSlug: "x", Quantity: 3},
	})
	if err != nil {
		t.Fatalf("mergeItems: %v", err)
	}
	if len(merged) != 2 || merged[0].Quantity != 4 || merged[1].Quantity != 2 {
		t.Errorf("merged = %+v", merged)
	}

	if _, err := mergeItems([]domain.OrderItemInput{
		{ProductSlug: "x", Quantity: 15},
		{ProductSlug: "x", Quantity: 15},
	}); err == nil {
		t.Error("expected quantity cap error")
	}
}
