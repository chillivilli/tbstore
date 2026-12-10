package repository

import (
	"strings"
	"testing"

	"github.com/basalt-test/tbstore/backend/internal/domain"
)

func TestLikePatternEscapesWildcards(t *testing.T) {
	cases := []struct{ in, want string }{
		{"sonic", "%sonic%"},
		{"щётка", "%щётка%"},
		{`100%`, `%100\%%`},
		{`a_b`, `%a\_b%`},
		{`back\slash`, `%back\\slash%`},
		{`%_%`, `%\%\_\%%`},
	}
	for _, tc := range cases {
		if got := likePattern(tc.in); got != tc.want {
			t.Errorf("likePattern(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestBuildProductWhereEmpty(t *testing.T) {
	where, args := buildProductWhere(domain.ProductQuery{})
	if where != "" {
		t.Errorf("where = %q, want empty", where)
	}
	if len(args) != 0 {
		t.Errorf("args = %v, want empty", args)
	}
}

func TestBuildProductWhereAllFilters(t *testing.T) {
	min, max := int64(10000), int64(900000)
	q := domain.ProductQuery{
		Category:      "electric",
		Search:        "sonic",
		Brands:        []string{"vibrato"},
		MinPriceCents: &min,
		MaxPriceCents: &max,
		InStockOnly:   true,
	}
	where, args := buildProductWhere(q)

	if len(args) != 5 {
		t.Fatalf("args = %v, want 5", args)
	}
	mustContain := []string{
		" WHERE ",
		"c.slug = $1",
		"(p.name ILIKE $2 OR p.brand ILIKE $2 OR p.description ILIKE $2)",
		"lower(p.brand) = ANY($3)",
		"p.price_cents >= $4",
		"p.price_cents <= $5",
		"p.stock > 0",
	}
	for _, frag := range mustContain {
		if !containsStr(where, frag) {
			t.Errorf("where %q missing fragment %q", where, frag)
		}
	}
	// Argument order must match placeholder numbering.
	if args[0] != "electric" {
		t.Errorf("arg1 = %v", args[0])
	}
	if args[1] != "%sonic%" {
		t.Errorf("arg2 = %v", args[1])
	}
	if brands, ok := args[2].([]string); !ok || len(brands) != 1 || brands[0] != "vibrato" {
		t.Errorf("arg3 = %v", args[2])
	}
	if args[3] != min || args[4] != max {
		t.Errorf("args4/5 = %v/%v", args[3], args[4])
	}
}

func TestBuildProductWherePartialFilters(t *testing.T) {
	// Only in-stock filter: no placeholders, no args.
	where, args := buildProductWhere(domain.ProductQuery{InStockOnly: true})
	if where != " WHERE p.stock > 0" {
		t.Errorf("where = %q", where)
	}
	if len(args) != 0 {
		t.Errorf("args = %v", args)
	}

	// Search alone gets a single placeholder reused across columns.
	where, args = buildProductWhere(domain.ProductQuery{Search: "x"})
	if !containsStr(where, "$1") || len(args) != 1 {
		t.Errorf("where = %q args = %v", where, args)
	}
}

func TestSortSQLWhitelist(t *testing.T) {
	for _, s := range []domain.Sort{
		domain.SortNewest, domain.SortPriceAsc, domain.SortPriceDesc,
		domain.SortRating, domain.SortPopular,
	} {
		if _, ok := sortSQL[s]; !ok {
			t.Errorf("sortSQL missing entry for %q", s)
		}
	}
	if _, ok := sortSQL[domain.Sort("bogus; DROP TABLE products--")]; ok {
		t.Error("unknown sort must not be present in sortSQL")
	}
}

func containsStr(s, sub string) bool {
	return strings.Contains(s, sub)
}
