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

import { ApiError, api } from '@/api/client'
import ProductPage from '@/pages/ProductPage.vue'
import router from '@/router'
import { makeCategory, makeProduct } from '@/test/fixtures'
import { testStubs } from '@/test/stubs'

const SLUG = 'vibrato-sonic-one'
let wrapper: VueWrapper | undefined

beforeEach(async () => {
  vi.clearAllMocks()
  vi.mocked(api.product).mockResolvedValue(makeProduct({ stock: 12 }))
  vi.mocked(api.categories).mockResolvedValue({ categories: [] })
  await router.push('/')
})

afterEach(() => {
  wrapper?.unmount()
  wrapper = undefined
})

async function mountProduct(slug = SLUG): Promise<VueWrapper> {
  await router.push(`/products/${slug}`)
  wrapper = mount(ProductPage, {
    props: { slug },
    global: { plugins: [router, createPinia()], stubs: testStubs },
  })
  return wrapper
}

describe('ProductPage', () => {
  it('рендерит товар с характеристиками', async () => {
    vi.mocked(api.categories).mockResolvedValue({ categories: [makeCategory()] })
    const w = await mountProduct()
    await vi.waitFor(() => expect(w.find('[data-testid="product-page"]').exists()).toBe(true))

    expect(w.find('h1').text()).toBe('Vibrato Sonic One')
    expect(w.text()).toContain('Vibrato')
    expect(w.text()).toContain('5 режимов')
    expect(w.find('[data-testid="stock-note"]').text()).toBe('В наличии')
    expect(w.text()).toContain('4,7')
    // Хлебные крошки показывают имя категории, а не слаг.
    expect(w.text()).toContain('Электрические щётки')
  })

  it('показывает низкий остаток', async () => {
    vi.mocked(api.product).mockResolvedValue(makeProduct({ stock: 3 }))
    const w = await mountProduct()
    await vi.waitFor(() => expect(w.find('[data-testid="stock-note"]').text()).toBe('Осталось 3 шт.'))
  })

  it('блокирует покупку при отсутствии остатка', async () => {
    vi.mocked(api.product).mockResolvedValue(makeProduct({ stock: 0 }))
    const w = await mountProduct()
    await vi.waitFor(() => {
      expect(w.find('[data-testid="add-to-cart"]').attributes('disabled')).toBeDefined()
    })
    expect(w.find('[data-testid="add-to-cart"]').text()).toBe('Нет в наличии')
  })

  it('добавляет в корзину и предлагает перейти туда', async () => {
    const w = await mountProduct()
    await vi.waitFor(() => expect(w.find('[data-testid="add-to-cart"]').exists()).toBe(true))

    await w.find('[data-testid="add-to-cart"]').trigger('click')

    expect(w.find('[data-testid="go-to-cart"]').exists()).toBe(true)
    expect(w.find('[data-testid="go-to-cart"]').text()).toContain('Перейти в корзину')
  })

  it('ограничивает количество остатком', async () => {
    vi.mocked(api.product).mockResolvedValue(makeProduct({ stock: 2 }))
    const w = await mountProduct()
    await vi.waitFor(() => expect(w.find('[data-testid="quantity"]').exists()).toBe(true))

    const plus = w.find('button[aria-label="Увеличить количество"]')
    await plus.trigger('click')
    await plus.trigger('click')
    await plus.trigger('click')

    // Счётчик клампится остатком: после клитов не выше 2.
    const input = w.find('input[aria-label="Количество"]').element as HTMLInputElement
    expect(input.value).toBe('2')
  })

  it('показывает 404 для несуществующего товара', async () => {
    vi.mocked(api.product).mockRejectedValue(
      new ApiError(404, 'not_found', 'product not found'),
    )
    const w = await mountProduct('no-such-product')
    await vi.waitFor(() => {
      expect(w.text()).toContain('Товар не найден')
    })
  })

  it('показывает ошибку загрузки с повтором', async () => {
    vi.mocked(api.product).mockRejectedValue(new Error('network'))
    const w = await mountProduct()
    await vi.waitFor(() => {
      expect(w.text()).toContain('Не удалось загрузить товар')
    })

    vi.mocked(api.product).mockResolvedValue(makeProduct())
    await w.find('button').trigger('click') // «Повторить»
    await vi.waitFor(() => {
      expect(w.text()).not.toContain('Не удалось загрузить товар')
    })
  })
})
