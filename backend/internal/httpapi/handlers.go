package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/basalt-test/tbstore/backend/internal/domain"
	"github.com/basalt-test/tbstore/backend/internal/service"
)

const (
	maxOrderBodyBytes = 1 << 20 // 1 MiB — far above any legitimate order
	maxPriceRubles    = 100_000_000
	maxBrandsParam    = 10
	maxBrandLen       = 64
	readyTimeout      = 2 * time.Second
)

// handleHealth is the liveness probe: 200 while the process runs.
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// handleReady is the readiness probe: pings dependencies with a
// short timeout so a stuck DB drains the pod from the service.
func (s *Server) handleReady(w http.ResponseWriter, r *http.Request) {
	if s.ready != nil {
		ctx, cancel := context.WithTimeout(r.Context(), readyTimeout)
		defer cancel()
		if err := s.ready(ctx); err != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "degraded"})
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

func (s *Server) handleCategories(w http.ResponseWriter, r *http.Request) {
	cats, err := s.catalog.Categories(r.Context())
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"categories": cats})
}

func (s *Server) handleBrands(w http.ResponseWriter, r *http.Request) {
	brands, err := s.catalog.Brands(r.Context())
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"brands": brands})
}

func (s *Server) handleListProducts(w http.ResponseWriter, r *http.Request) {
	q, errs := parseListQuery(r)
	if len(errs) > 0 {
		writeError(w, http.StatusBadRequest, "validation_error",
			"проверьте параметры запроса", errs...)
		return
	}
	list, err := s.catalog.ListProducts(r.Context(), q)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (s *Server) handleGetProduct(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	if !domain.ValidSlug(slug) {
		writeError(w, http.StatusBadRequest, "validation_error", "некорректный slug товара")
		return
	}
	p, err := s.catalog.GetProduct(r.Context(), slug)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (s *Server) handleCreateOrder(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxOrderBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	var input domain.OrderInput
	if err := dec.Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "не удалось разобрать тело запроса")
		return
	}
	if dec.More() {
		writeError(w, http.StatusBadRequest, "invalid_json", "в теле запроса должен быть один JSON-объект")
		return
	}

	order, err := s.orders.CreateOrder(r.Context(), input)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	w.Header().Set("Location", "/api/v1/orders/"+order.Number)
	writeJSON(w, http.StatusCreated, order)
}

func (s *Server) handleGetOrder(w http.ResponseWriter, r *http.Request) {
	number := r.PathValue("number")
	email := strings.TrimSpace(r.URL.Query().Get("email"))
	order, err := s.orders.GetOrder(r.Context(), number, email)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, order)
}

func (s *Server) handleNotFound(w http.ResponseWriter, r *http.Request) {
	writeError(w, http.StatusNotFound, "not_found", "не найдено")
}

// fe is a shorthand for building field errors.
func fe(field, msg string) domain.FieldError {
	return domain.FieldError{Field: field, Message: msg}
}

// parseListQuery validates catalogue query parameters and converts
// them into a domain query. Prices arrive in rubles, stored as kopecks.
func parseListQuery(r *http.Request) (domain.ProductQuery, []domain.FieldError) {
	qv := r.URL.Query()
	var (
		q    domain.ProductQuery
		errs []domain.FieldError
	)

	if c := strings.TrimSpace(qv.Get("category")); c != "" {
		if !domain.ValidSlug(c) {
			errs = append(errs, fe("category", "некорректная категория"))
		} else {
			q.Category = c
		}
	}

	if srch := strings.TrimSpace(qv.Get("search")); srch != "" {
		if utf8.RuneCountInString(srch) > service.MaxSearchRunes {
			errs = append(errs, fe("search", "поисковый запрос слишком длинный"))
		} else {
			q.Search = srch
		}
	}

	if b := strings.TrimSpace(qv.Get("brands")); b != "" {
		parts := strings.Split(b, ",")
		if len(parts) > maxBrandsParam {
			errs = append(errs, fe("brands", "максимум 10 брендов"))
		}
		for _, p := range parts {
			p = strings.TrimSpace(p)
			if p == "" {
				continue
			}
			if len(p) > maxBrandLen {
				errs = append(errs, fe("brands", "название бренда слишком длинное"))
				continue
			}
			q.Brands = append(q.Brands, p)
		}
	}

	minP, err := parsePriceParam(qv, "min_price")
	if err != nil {
		errs = append(errs, fe("min_price", "некорректная минимальная цена"))
	} else if minP != nil {
		q.MinPriceCents = minP
	}
	maxP, err := parsePriceParam(qv, "max_price")
	if err != nil {
		errs = append(errs, fe("max_price", "некорректная максимальная цена"))
	} else if maxP != nil {
		q.MaxPriceCents = maxP
	}

	if v := qv.Get("in_stock"); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			errs = append(errs, fe("in_stock", "ожидается true или false"))
		} else {
			q.InStockOnly = b
		}
	}

	if so := strings.TrimSpace(qv.Get("sort")); so != "" {
		sort, ok := domain.ParseSort(so)
		if !ok {
			errs = append(errs, fe("sort", "неизвестная сортировка"))
		} else {
			q.Sort = sort
		}
	}

	if p := qv.Get("page"); p != "" {
		n, err := strconv.Atoi(p)
		if err != nil || n < 1 || n > 100000 {
			errs = append(errs, fe("page", "некорректный номер страницы"))
		} else {
			q.Page = n
		}
	}

	if ps := qv.Get("page_size"); ps != "" {
		n, err := strconv.Atoi(ps)
		if err != nil || n < 1 || n > domain.MaxPerPage {
			errs = append(errs, fe("page_size", "размер страницы от 1 до 48"))
		} else {
			q.PageSize = n
		}
	}

	if len(errs) > 0 {
		return q, errs
	}
	return q, nil
}

// parsePriceParam reads an optional non-negative ruble amount (in
// whole rubles) and converts it to kopecks.
func parsePriceParam(qv url.Values, name string) (*int64, error) {
	v := strings.TrimSpace(qv.Get(name))
	if v == "" {
		return nil, nil
	}
	rubles, err := strconv.ParseInt(v, 10, 64)
	if err != nil || rubles < 0 || rubles > maxPriceRubles {
		return nil, errors.New("invalid price")
	}
	cents := rubles * 100
	return &cents, nil
}
