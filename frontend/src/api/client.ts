// Тонкий клиент REST API. Все цены едут в копееках,
// параметры мин/макс цены — в рублях (так ждёт бэкенд).

import type {
  ApiErrorBody,
  ApiFieldError,
  Category,
  Order,
  OrderInput,
  Product,
  ProductList,
  ProductQuery,
} from '@/types'

const BASE = '/api/v1'

export class ApiError extends Error {
  constructor(
    readonly status: number,
    readonly code: string,
    message: string,
    readonly fields: ApiFieldError[] = [],
  ) {
    super(message)
    this.name = 'ApiError'
  }
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const headers: Record<string, string> = { Accept: 'application/json' }
  if (init?.body !== undefined) headers['Content-Type'] = 'application/json'

  const res = await fetch(BASE + path, { ...init, headers })

  if (!res.ok) {
    let body: ApiErrorBody | null = null
    try {
      body = (await res.json()) as ApiErrorBody
    } catch {
      // Тело не JSON — используем дефолтное сообщение.
    }
    const err = body?.error
    throw new ApiError(
      res.status,
      err?.code ?? 'internal_error',
      err?.message ?? 'Сервер временно недоступен, попробуйте позже',
      err?.fields ?? [],
    )
  }

  return res.json() as Promise<T>
}

// Собирает query-строку, пропуская пустые значения.
export function buildQuery(params: ProductQuery): string {
  const qs = new URLSearchParams()
  if (params.category) qs.set('category', params.category)
  if (params.search) qs.set('search', params.search)
  if (params.brands?.length) qs.set('brands', params.brands.join(','))
  if (params.min_price !== undefined) qs.set('min_price', String(params.min_price))
  if (params.max_price !== undefined) qs.set('max_price', String(params.max_price))
  if (params.in_stock) qs.set('in_stock', 'true')
  if (params.sort) qs.set('sort', params.sort)
  if (params.page !== undefined) qs.set('page', String(params.page))
  if (params.page_size !== undefined) qs.set('page_size', String(params.page_size))
  const s = qs.toString()
  return s ? `?${s}` : ''
}

export const api = {
  categories(): Promise<{ categories: Category[] }> {
    return request('/categories')
  },

  brands(): Promise<{ brands: string[] }> {
    return request('/brands')
  },

  products(query: ProductQuery = {}): Promise<ProductList> {
    return request(`/products${buildQuery(query)}`)
  },

  product(slug: string): Promise<Product> {
    return request(`/products/${encodeURIComponent(slug)}`)
  },

  createOrder(input: OrderInput): Promise<Order> {
    return request('/orders', { method: 'POST', body: JSON.stringify(input) })
  },

  order(number: string, email: string): Promise<Order> {
    const qs = new URLSearchParams({ email })
    return request(`/orders/${encodeURIComponent(number)}?${qs.toString()}`)
  },
}
