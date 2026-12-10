import { afterEach, describe, expect, it, vi } from 'vitest'

import { ApiError, api, buildQuery } from '@/api/client'
import { makeOrder, makeProduct, makeProductList } from '@/test/fixtures'

function jsonResponse(status: number, body: unknown): Response {
  return {
    ok: status >= 200 && status < 300,
    status,
    json: async () => body,
  } as Response
}

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('buildQuery', () => {
  it('возвращает пустую строку без параметров', () => {
    expect(buildQuery({})).toBe('')
  })

  it('собирает полный набор параметров', () => {
    const qs = buildQuery({
      category: 'kids',
      search: 'детская',
      brands: ['KidsSmile', 'MiniBrush'],
      min_price: 100,
      max_price: 5000,
      in_stock: true,
      sort: 'price_asc',
      page: 2,
      page_size: 12,
    })
    expect(qs).toContain('category=kids')
    expect(qs).toContain('search=' + encodeURIComponent('детская'))
    expect(qs).toContain('brands=KidsSmile%2CMiniBrush')
    expect(qs).toContain('min_price=100')
    expect(qs).toContain('max_price=5000')
    expect(qs).toContain('in_stock=true')
    expect(qs).toContain('sort=price_asc')
    expect(qs).toContain('page=2')
    expect(qs).toContain('page_size=12')
  })

  it('пропускает пустые значения', () => {
    expect(buildQuery({ category: '', brands: [], in_stock: false })).toBe('')
  })
})

describe('api', () => {
  it('categories обращается к /api/v1/categories', async () => {
    const fetchMock = vi.fn().mockResolvedValue(
      jsonResponse(200, { categories: [{ id: 1, slug: 'eco', name: 'Эко', description: '', position: 1 }] }),
    )
    vi.stubGlobal('fetch', fetchMock)

    const result = await api.categories()

    expect(fetchMock).toHaveBeenCalledOnce()
    const [url, init] = fetchMock.mock.calls[0] as unknown as [string, RequestInit]
    expect(url).toBe('/api/v1/categories')
    expect((init.headers as Record<string, string>).Accept).toBe('application/json')
    expect(result.categories).toHaveLength(1)
  })

  it('brands обращается к /api/v1/brands', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(jsonResponse(200, { brands: ['Vibrato'] })))
    expect((await api.brands()).brands).toEqual(['Vibrato'])
  })

  it('products передаёт query-параметры', async () => {
    const fetchMock = vi.fn().mockResolvedValue(jsonResponse(200, makeProductList([makeProduct()])))
    vi.stubGlobal('fetch', fetchMock)

    const result = await api.products({ category: 'eco', page: 3, sort: 'rating' })

    const [url] = fetchMock.mock.calls[0] as unknown as [string]
    expect(url).toContain('/api/v1/products?')
    expect(url).toContain('category=eco')
    expect(url).toContain('page=3')
    expect(url).toContain('sort=rating')
    expect(result.items).toHaveLength(1)
  })

  it('product кодирует slug', async () => {
    const fetchMock = vi.fn().mockResolvedValue(jsonResponse(200, makeProduct()))
    vi.stubGlobal('fetch', fetchMock)

    await api.product('a b/c')

    const [url] = fetchMock.mock.calls[0] as unknown as [string]
    expect(url).toBe('/api/v1/products/a%20b%2Fc')
  })

  it('createOrder отправляет JSON с Content-Type', async () => {
    const order = makeOrder()
    const fetchMock = vi.fn().mockResolvedValue(jsonResponse(201, order))
    vi.stubGlobal('fetch', fetchMock)

    const input = {
      customer: { name: 'Иван', email: 'ivan@example.com', phone: '', address: 'Тверская 1' },
      comment: '',
      payment_method: 'card',
      items: [{ product_slug: 'vibrato-sonic-one', quantity: 1 }],
    }
    const result = await api.createOrder(input)

    const [url, init] = fetchMock.mock.calls[0] as unknown as [string, RequestInit]
    expect(url).toBe('/api/v1/orders')
    expect(init.method).toBe('POST')
    expect((init.headers as Record<string, string>)['Content-Type']).toBe('application/json')
    expect(JSON.parse(init.body as string)).toEqual(input)
    expect(result.number).toBe(order.number)
  })

  it('order подставляет email в query', async () => {
    const fetchMock = vi.fn().mockResolvedValue(jsonResponse(200, makeOrder()))
    vi.stubGlobal('fetch', fetchMock)

    await api.order('TB-261210-ABCDEF', 'ivan@example.com')

    const [url] = fetchMock.mock.calls[0] as unknown as [string]
    expect(url).toBe('/api/v1/orders/TB-261210-ABCDEF?email=ivan%40example.com')
  })

  describe('ошибки', () => {
    it('превращает тело ошибки в ApiError', async () => {
      vi.stubGlobal(
        'fetch',
        vi.fn().mockResolvedValue(
          jsonResponse(400, {
            error: {
              code: 'validation_error',
              message: 'validation failed',
              fields: [{ field: 'customer.email', message: 'укажите email' }],
            },
          }),
        ),
      )

      const error = await api.categories().catch((e: unknown) => e)
      expect(error).toBeInstanceOf(ApiError)
      const apiError = error as ApiError
      expect(apiError.status).toBe(400)
      expect(apiError.code).toBe('validation_error')
      expect(apiError.fields).toEqual([{ field: 'customer.email', message: 'укажите email' }])
    })

    it('использует дефолты, если тело не JSON', async () => {
      vi.stubGlobal(
        'fetch',
        vi.fn().mockResolvedValue({
          ok: false,
          status: 502,
          json: async () => {
            throw new Error('not json')
          },
        } as unknown as Response),
      )

      const error = (await api.brands().catch((e: unknown) => e)) as ApiError
      expect(error).toBeInstanceOf(ApiError)
      expect(error.status).toBe(502)
      expect(error.code).toBe('internal_error')
      expect(error.message).toBe('Сервер временно недоступен, попробуйте позже')
      expect(error.fields).toEqual([])
    })
  })
})
