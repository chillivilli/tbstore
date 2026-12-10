import { mount, type VueWrapper } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

vi.mock('@/api/client', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@/api/client')>()
  return {
    ...actual,
    api: {
      categories: vi.fn(),
      brands: vi.fn(),
      products: vi.fn(),
      product: vi.fn(),
      createOrder: vi.fn(),
      order: vi.fn(),
    },
  }
})

import { api } from '@/api/client'
import HomePage from '@/pages/HomePage.vue'
import router from '@/router'
import { makeCategory, makeProduct, makeProductList } from '@/test/fixtures'

let wrapper: VueWrapper | undefined

beforeEach(() => {
  vi.clearAllMocks()
  vi.mocked(api.categories).mockResolvedValue({
    categories: [
      makeCategory(),
      makeCategory({ id: 2, slug: 'manual', name: 'Ручные щётки' }),
      makeCategory({ id: 3, slug: 'kids', name: 'Детские щётки' }),
      makeCategory({ id: 4, slug: 'eco', name: 'Эко и бамбук' }),
    ],
  })
  vi.mocked(api.products).mockResolvedValue(
    makeProductList([makeProduct(), makeProduct({ slug: 'b', name: 'B' }), makeProduct({ slug: 'c', name: 'C' }), makeProduct({ slug: 'd', name: 'D' })], { total: 24, total_pages: 2 }),
  )
})

afterEach(() => {
  wrapper?.unmount()
  wrapper = undefined
})

async function mountHome(): Promise<VueWrapper> {
  wrapper = mount(HomePage, { global: { plugins: [router, createPinia()] } })
  return wrapper
}

describe('HomePage', () => {
  it('рендерит герой с заголовком и категориями', async () => {
    const w = await mountHome()
    expect(w.find('h1').text()).toBe('Щётки, которые подходят именно вам')
    await vi.waitFor(() => {
      expect(w.findAll('a[href="/catalog?category=electric"]').length).toBeGreaterThan(0)
    })
    expect(w.text()).toContain('Новинки')
    expect(w.text()).toContain('Популярное')
  })

  it('показывает по 4 товара в новинках и популярном', async () => {
    const w = await mountHome()
    await vi.waitFor(() => {
      expect(w.findAll('[data-testid="product-card"]')).toHaveLength(8)
    })
  })

  it('показывает ошибку и позволяет повторить', async () => {
    vi.mocked(api.categories).mockRejectedValue(new Error('boom'))
    const w = await mountHome()

    await vi.waitFor(() => {
      expect(w.text()).toContain('Не удалось загрузить главную')
    })

    vi.mocked(api.categories).mockResolvedValue({ categories: [makeCategory()] })
    vi.mocked(api.products).mockResolvedValue(makeProductList([]))
    await w.get('button').trigger('click') // «Повторить»
    await vi.waitFor(() => {
      expect(w.text()).not.toContain('Не удалось загрузить главную')
      expect(w.find('a[href="/catalog?category=electric"]').exists()).toBe(true)
    })
  })
})
