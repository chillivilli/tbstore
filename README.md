# Пенка — интернет-магазин зубных щёток

Продакшн-решение, рассчитанное на ~1000 rps и запуск в Kubernetes: Go-API + PostgreSQL
сзади, Vue 3 SPA на nginx спереди. Вся разработка и тестирование — в Docker, хост-система
не засоряется пакетами (нужны только docker, make и, для unit-тестов фронта, node 24 с
локальными `node_modules`).

Каталог: 24 товара, 4 категории (электрические, ручные, детские, бамбуковые), 9 брендов.
Вместо фотографий — параметрические SVG-иллюстрации щёток.

## Архитектура

```
                ┌───────────────┐
   браузер ───▶ │ nginx (SPA)   │ ── /            → статика Vue-сборки
                │ frontend:8080 │ ── /api/*       → proxy + keepalive-пул
                └──────┬────────┘
                       ▼
                ┌───────────────┐     ┌────────────────┐
                │ Go API :8080  │ ──▶ │ PostgreSQL 18  │
                │ stdlib mux    │     └────────────────┘
                └───────────────┘
   goroutine-пайплайн: rate-limit (per-IP token bucket) → request-id → slog →
   prometheus → singleflight → LRU+TTL кеш (каталог/товары/справочники) → pgx pool
```

Ключевые решения backend:

- **цены в копейках** (`int64`) — никакого float; фронт переводит в рубли через `Intl`;
- **LRU+TTL кеш** каталога и карточек + **singleflight** — горячие пути отдаются за
  доли миллисекунды и не «пробивают» БД толпой одновременных промахов;
- **транзакции с `SELECT FOR UPDATE`** и атомарным списанием остатка — заказ не может
  купить товар дважды при гонках (проверяется e2e и юнит-тестами с race-детектором);
- **rate limiter per-IP** (300 rps / burst 600) с доверием к `X-Forwarded-For`
  только когда стоит за прокси (`TRUST_PROXY_HEADERS`);
- миграции и сид каталога **встроены в бинарь** (`embed`) — контейнер поднимается с
  готовой БД без внешних шагов;
- graceful shutdown, таймауты HTTP-сервера, `/metrics` (Prometheus), `/healthz`,
  `/api/v1/readyz`.

## Быстрый старт

```bash
make up          # собрать образы и поднять postgres + backend + frontend
# магазин: http://localhost:3000
make ps          # статус и healthcheck'ы
make logs        # логи стека
make down        # остановить
```

После `make up` API доступен через nginx: `http://localhost:3000/api/v1/...`.

## Makefile

| Цель | Что делает |
|---|---|
| `make up` / `down` / `rebuild` | поднять / остановить / пересобрать стек |
| `make test` | все unit-тесты (backend + frontend) |
| `make test-backend` | Go-тесты в Docker: `-race`, atomic coverage |
| `make test-frontend` | Vitest + happy-dom + coverage (node на хосте, deps в `frontend/node_modules`) |
| `make test-e2e` | Playwright-прогон в Docker против поднятого стека |
| `make lint` | go vet + gofmt + ESLint + vue-tsc |
| `make load` | k6-нагрузочный тест каталога (стек должен быть поднят) |
| `make clean` | остановить стек и удалить volumes (включая данные БД) |

## Тесты

**Backend** (`make test-backend`): `go test ./... -race -count=1` с atomic-покрытием.
Итого ~70% statements: domain 100%, config 98%, cache 97%, httpapi 96%, service 97%.
Слой repository покрыт e2e-прогоном против живой PostgreSQL (юнит-моки SQL ничего
дополнительно не гарантируют).

**Frontend** (`make test-frontend`): 134 теста в 21 файле — стores, API-клиент,
валидация, форматтеры, все страницы и компоненты. Покрытие: 93.8% statements /
90% branches / 91.8% functions / 94.4% lines.

**E2E** (`make test-e2e`, нужен поднятый стек): 18 Playwright-тестов в двух проектах —
desktop (1440×900) и mobile (Pixel 5): главный экран, тема, каталог (фильтры, поиск с
дебаунсом, сортировка, пагинация, пустое состояние, сброс), полный цикл покупки
(товар → корзина → валидация формы → заказ → страница заказа), отслеживание заказа,
товар без остатка, 404-страницы. Браузеры — из образа
`mcr.microsoft.com/playwright:v1.65.0-noble`, версия `@playwright/test` закреплена
точно под образ.

## Нагрузочный тест

```bash
make up
make load        # BASE_URL можно переопределить: BASE_URL=http://host:port make load
```

`load/k6-catalog.js`: executor `ramping-arrival-rate`, разгон 50 → 250 → 500 → 750 →
**1000 rps**, плато 40 с, затухание. Смесь запросов: лента каталога с фильтрами (65%),
карточки товаров (30%), справочники (5%). Пороги: ошибки < 1%, p95 < 500 мс,
p99 < 1000 мс.

Каждый VU несёт стабильный «клиентский» IP в `X-Forwarded-For` (nginx дописывает
реальный, backend с `TRUST_PROXY_HEADERS=true` берёт левый) — per-IP лимитер видит
распределённую аудиторию, а не один источник.

Фактический прогон на одном ноутбуке (1 реплика backend, Docker-мост):

```
всего запросов:   85 499        ошибки: 0.00%
p95:              0.6 мс        p99: 0.9 мс        плато: 1000 rps × 40 с
```

Прогон поймал реальный дефект: без keepalive-пула в nginx при ~1000 rps исходные
порты исчерпывались в TIME_WAIT и ~36% запросов получало 502. Исправлено в
`frontend/nginx.conf` (upstream + `keepalive 256` + `proxy_set_header Connection ""`).

## Kubernetes

Kustomize-конфиги: `k8s/base` — приложение (namespace, ConfigMap, Deployment+Service
для backend и frontend, Ingress, HPA, PDB), `k8s/optional/postgres` — оверлей с
StatefulSet PostgreSQL для демо-кластера.

```bash
# вариант 1: приложение + PostgreSQL в кластере (демо-креды внутри!)
kubectl apply -k k8s/optional/postgres

# вариант 2: своя БД — секрет DATABASE_URL + base
kubectl apply -f k8s/secret.example.yaml   # поправить CHANGE_ME
kubectl apply -k k8s/base
```

Заложенное под 1000 rps и отказоустойчивость:

- **HPA**: backend 2→10 реплик при CPU 70% (`autoscaling/v2`);
- **PDB** на backend и frontend — по одной реплике в резерве при drains;
- **probes**: startup/liveness/readiness (readyz у backend проверяет БД);
- **topologySpreadConstraints** — реплики раскидываются по узлам/зонам;
- **securityContext**: non-root (backend uid 10001, nginx uid 101),
  `readOnlyRootFilesystem`, drop ALL capabilities, seccomp RuntimeDefault;
- ресурсы: requests/limits на все контейнеры; frontend — emptyDir на /tmp.

⚠️ `k8s/optional/postgres/postgres-secret.yaml` содержит **демо-пароль** `tbstore` —
только для локального/демо-кластера. Для прода — managed-БД или оператор с бэкапами.

Ingress по умолчанию ждёт хост `tbstore.local` (paths: `/api` → backend, `/` → frontend,
`proxy-body-size: 1m`).

## Конфигурация backend (env)

| Переменная | Дефолт | Смысл |
|---|---|---|
| `DATABASE_URL` | — (обязательно) | postgres://… |
| `HTTP_ADDR` | `:8080` | адрес HTTP-сервера |
| `LOG_LEVEL` | `info` | debug/info/warn/error (slog, JSON) |
| `CACHE_TTL` | `30s` | TTL кеша каталога |
| `CACHE_MAX_ENTRIES` | `2000` | размер LRU |
| `RATE_LIMIT_ENABLED` | `true` | вкл/выкл лимитер |
| `RATE_LIMIT_RPS` / `RATE_LIMIT_BURST` | `300` / `600` | per-IP токен-бакет |
| `TRUST_PROXY_HEADERS` | `false` | доверять X-Forwarded-For |
| `DB_MAX_CONNS` | `25` | пул pgx |
| `READ/WRITE/IDLE/READ_HEADER/SHUTDOWN_TIMEOUT` | 15s/30s/120s/5s/15s | таймауты сервера |
| `METRICS_PATH` | `/metrics` | путь Prometheus |

## API

Base: `/api/v1`. Цены — в копейках (`*_cents`).

| Метод и путь | Назначение |
|---|---|
| `GET /categories` | категории (`{categories}`) |
| `GET /brands` | бренды (`{brands}`) |
| `GET /products?category&search&brands&min_price&max_price&in_stock&sort&page&page_size` | лента: `{items,total,page,page_size,total_pages}` |
| `GET /products/{slug}` | карточка товара |
| `POST /orders` | заказ → `201` + `{order}` + `Location` |
| `GET /orders/{number}?email=…` | заказ для отслеживания |
| `GET /healthz`, `GET /readyz` | пробы |
| `GET /metrics` | Prometheus |

Ошибки — конверт `{error: {code, message, fields[]}}`:
`validation_error` (400), `out_of_stock` (409), `not_found` (404), `rate_limited` (429),
`internal_error` (500). Сортировки: `popular`, `newest`, `price_asc`, `price_desc`, `rating`.

## Дизайн «Пенка»

- палитра: фарфор `#F4F7F6`, чернильно-хвойный `#123331`, брендовый тил `#107A6E`,
  коралл `#E5533D` (скидки), амбер (низкий остаток); тёмная тема — глубокая хвоя
  `#0E211F` с ярким тиловым `#3ECFB9`;
- шрифт Onest Variable (variable-оси, fluid display-шкалы через `clamp()`);
- Tailwind CSS 4 (CSS-first `@theme`-токены, кастомная утилита `bristles` — мотив
  щетины), светлая/тёмная тема через `html[data-theme]` + pre-mount скрипт (без flash);
- движение только «отвечает на действие» + `prefers-reduced-motion` kill-switch;
- a11y: skip-link, aria-разметка фильтров/пагинации/звёзд, фокус-кольца, контраст.

## Структура репозитория

```
backend/    Go-API: cmd/server, internal/{config,domain,repository,service,httpapi,cache},
            migrations/ (embed), Dockerfile (multi-stage, non-root)
frontend/   Vue 3 SPA: src/{api,components,pages,stores,router,utils,test}, nginx.conf,
            Dockerfile (node build → nginx, non-root)
e2e/        Playwright: playwright.config.ts, tests/, Dockerfile (образ с браузерами)
load/       k6-скрипт каталога
k8s/        kustomize: base/ + optional/postgres/ + secret.example.yaml
Makefile    все команды выше
```
