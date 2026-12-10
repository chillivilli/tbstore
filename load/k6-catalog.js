// Нагрузочный тест каталога: разгон до 1000 rps через nginx (:3000).
//
// Запуск: make load (стек должен быть поднят: make up).
// BASE_URL можно переопределить: BASE_URL=http://host:port make load.
//
// Лимиты API — per-client-IP (300 rps / burst 600). Каждый VU несёт стабильный
// «клиентский» IP в X-Forwarded-For: nginx дописывает реальный адрес, бэкенд
// (TRUST_PROXY_HEADERS=true) берёт левый — так лимитер видит распределённую
// аудиторию, а не один источник, и тест проверяет пайплайн, а не порог 429.
//
// Sleep 20 мс между итерациями удерживает ~1000×0.022 ≈ 22–50 одновременных VU,
// т.е. столько же «клиентских» IP: каждый выдаёт ~20–45 rps — заметно ниже
// лимита 300 rps/IP, как у реальных пользователей.
//
// Метрики дизайн-цели: p95 < 500 мс, ошибки < 1% на 1000 rps.

import http from 'k6/http'
import { check, sleep } from 'k6'

const BASE_URL = __ENV.BASE_URL || 'http://localhost:3000'

const PRODUCT_SLUGS = [
  'puresoft-classic-fresh',
  'ecobristle-bamboo-classic',
  'dentpro-sonic-pro-s',
  'minibrush-rainbow',
  'freshline-triple-clean',
]

// Варианты запросов к ленте товаров: кеш (популярное), фильтры, поиск.
const LIST_VARIANTS = [
  '/api/v1/products?page_size=24&sort=popular',
  '/api/v1/products?category=electric&sort=price_asc&page_size=24',
  '/api/v1/products?search=%D1%89%D1%91%D1%82%D0%BA%D0%B0&page_size=24',
  '/api/v1/products?brands=PureSoft&in_stock=true&page_size=24',
]

// Стабильный «IP клиента» на VU: 10.20.<vu_id>>8>.<vu_id&255>.
// __VU — встроенная глобальная k6 (номер VU), в ESM exec не автоимпортируется.
function clientIP() {
  const id = __VU
  return `10.20.${(id >> 8) & 255}.${id & 255}`
}

export const options = {
  summaryTrendStats: ['avg', 'min', 'med', 'max', 'p(90)', 'p(95)', 'p(99)'],
  scenarios: {
    catalog: {
      executor: 'ramping-arrival-rate',
      startRate: 50,
      timeUnit: '1s',
      preAllocatedVUs: 100,
      maxVUs: 400,
      stages: [
        { target: 250, duration: '20s' },
        { target: 500, duration: '20s' },
        { target: 750, duration: '20s' },
        { target: 1000, duration: '20s' },
        { target: 1000, duration: '40s' }, // плато на проектной цели
        { target: 0, duration: '10s' },
      ],
    },
  },
  thresholds: {
    http_req_failed: ['rate<0.01'],
    http_req_duration: ['p(95)<500', 'p(99)<1000'],
    checks: ['rate>0.99'],
  },
}

export default function () {
  const params = { headers: { 'X-Forwarded-For': clientIP() } }
  const roll = Math.random()

  let res
  let name
  if (roll < 0.65) {
    // Лента каталога (разные фильтры — часть промахов кеша).
    name = 'catalog list'
    res = http.get(`${BASE_URL}${LIST_VARIANTS[__ITER % LIST_VARIANTS.length]}`, params)
    check(res, {
      [`${name}: 200`]: (r) => r.status === 200,
      [`${name}: items[]`]: (r) => {
        try {
          return Array.isArray(r.json('items'))
        } catch {
          return false
        }
      },
    })
  } else if (roll < 0.95) {
    // Карточка товара.
    const slug = PRODUCT_SLUGS[__ITER % PRODUCT_SLUGS.length]
    name = `product ${slug}`
    res = http.get(`${BASE_URL}/api/v1/products/${slug}`, params)
    check(res, {
      [`${name}: 200`]: (r) => r.status === 200,
      [`${name}: slug`]: (r) => {
        try {
          return r.json('slug') === slug
        } catch {
          return false
        }
      },
    })
  } else {
    // Справочники (максимально кешируемый путь).
    name = 'categories'
    res = http.get(`${BASE_URL}/api/v1/categories`, params)
    check(res, {
      [`${name}: 200`]: (r) => r.status === 200,
      [`${name}: categories[]`]: (r) => {
        try {
          return Array.isArray(r.json('categories'))
        } catch {
          return false
        }
      },
    })
  }

  sleep(0.02)
}

export function handleSummary(data) {
  const p = (path) => {
    const m = data.metrics[path]
    return m && m.values ? m.values : {}
  }
  const dur = p('http_req_duration')
  const failed = p('http_req_failed')
  const lines = [
    '',
    '—— Итог нагрузочного теста каталога ——',
    `  всего запросов:   ${p('http_reqs').count ?? '—'}`,
    `  ошибки:           ${((failed.rate ?? 0) * 100).toFixed(2)}%`,
    `  p50:              ${(dur['p(50)'] ?? 0).toFixed(1)} мс`,
    `  p95:              ${(dur['p(95)'] ?? 0).toFixed(1)} мс   (цель < 500 мс)`,
    `  p99:              ${(dur['p(99)'] ?? 0).toFixed(1)} мс   (цель < 1000 мс)`,
    `  средний rps:      ${(p('http_reqs').rate ?? 0).toFixed(0)}`,
    '',
  ]
  return { stdout: lines.join('\n') }
}
