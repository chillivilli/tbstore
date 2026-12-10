-- Фильтр по бренду сравнивает имена без учёта регистра
-- (см. buildProductWhere), поэтому индекс — по выражению.
CREATE INDEX IF NOT EXISTS products_brand_lower_idx ON products (lower(brand));
