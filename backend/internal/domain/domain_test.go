package domain

import (
	"strings"
	"testing"
)

func TestParseSort(t *testing.T) {
	valid := []Sort{SortNewest, SortPriceAsc, SortPriceDesc, SortRating, SortPopular}
	for _, s := range valid {
		got, ok := ParseSort(string(s))
		if !ok || got != s {
			t.Errorf("ParseSort(%q) = %q, %v; want %q, true", s, got, ok, s)
		}
	}
	for _, bad := range []string{"", "random", "PRICE_ASC", "newest,drop"} {
		if _, ok := ParseSort(bad); ok {
			t.Errorf("ParseSort(%q) should be invalid", bad)
		}
	}
}

func TestValidSlug(t *testing.T) {
	valid := []string{
		"a",
		"vibrato-pulse-pro-7000",
		"electric",
		"0",
		"product-1",
		strings.Repeat("a", 128),
	}
	for _, s := range valid {
		if !ValidSlug(s) {
			t.Errorf("ValidSlug(%q) = false, want true", s)
		}
	}
	invalid := []string{
		"",
		"Upper",
		"has space",
		"-leading",
		"trailing-",
		"double--dash", // actually valid per regex? no: [a-z0-9]+ requires non-empty segments, so "double--dash" is INVALID
		"dot.sep",
		"under_score",
		strings.Repeat("a", 129),
	}
	for _, s := range invalid {
		if ValidSlug(s) {
			t.Errorf("ValidSlug(%q) = true, want false", s)
		}
	}
}

func TestProductInStock(t *testing.T) {
	p := Product{Stock: 0}
	if p.InStock() {
		t.Error("stock 0 should not be in stock")
	}
	p.Stock = 1
	if !p.InStock() {
		t.Error("stock 1 should be in stock")
	}
}

func TestValidationErrorString(t *testing.T) {
	e := &ValidationError{Fields: []FieldError{
		{Field: "customer.email", Message: "укажите корректный email"},
		{Field: "items", Message: "добавьте хотя бы один товар"},
	}}
	s := e.Error()
	if !strings.Contains(s, "customer.email") || !strings.Contains(s, "items") {
		t.Errorf("Error() = %q, should contain field names", s)
	}
}

func TestOutOfStockErrorString(t *testing.T) {
	e := &OutOfStockError{ProductSlug: "freshline-compact-travel", Requested: 5, Available: 2}
	s := e.Error()
	if !strings.Contains(s, "freshline-compact-travel") || !strings.Contains(s, "5") || !strings.Contains(s, "2") {
		t.Errorf("Error() = %q, should mention slug and quantities", s)
	}
}
