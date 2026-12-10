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
import CatalogPage from '@/pages/CatalogPage.vue'
import router from '@/router'
import { makeCategory, makeProduct, makeProductList } from '@/test/fixtures'

let wrapper: VueWrapper | undefined

beforeEach(async () => {
  vi.clearAllMocks()
  vi.mocked(api.categories).mockResolvedValue({
    categories: [makeCategory(), makeCategory({ id: 2, slug: 'kids', name: 'Детские щётки' })],
  })
  vi.mocked(api.brands).mockResolvedValue({ brands: ['Vibrato', 'KidsSmile'] })
  vi.mocked(api.products).mockResolvedValue(
    makeProductList([makeProduct(), makeProduct({ slug: 'b', name: 'B' })], { total: 2 }),
  )
  await router.push('/')
})

afterEach(() => {
  wrapper?.unmount()
  wrapper = undefined
})

async function mountCatalog(query = ''): Promise<VueWrapper> {
  await router.push(`/catalog${query}`)
  wrapper = mount(CatalogPage, { global: { plugins: [router, createPinia()] } })
  return wrapper
}

describe('CatalogPage', () => {
  it('рендерит товары и счётчик результатов', async () => {
    const w = await mountCatalog()
    await vi.waitFor(() => {
      expect(w.findAll('[data-testid="product-card"]')).toHaveLength(2)
    })
    expect(w.find('[data-testid="results-count"]').text()).toBe('Найдено: 2 товара')
  })

  it('при смене фильтра старые карточки остаются на месте, без скелетонов', async () => {
    const w = await mountCatalog()
    await vi.waitFor(() => {
      expect(w.findAll('[data-testid="product-card"]')).toHaveLength(2)
    })

    // Следующий ответ намеренно затягиваем: разрешим его вручную позже.
    let release: (() => void) | undefined
    vi.mocked(api.products).mockImplementationOnce(
      () =>
        new Promise((resolve) => {
          release = () =>
            resolve(makeProductList([makeProduct({ slug: 'c', name: 'C' })], { total: 1 }))
        }),
    )

    // Радио категорий рисуются после ответа /categories.
    await vi.waitFor(() => {
      expect(w.find('[data-testid="category-kids"]').exists()).toBe(true)
    })
    await w.find('[data-testid="category-kids"]').trigger('change')

    // Сетка гаснет (запрос ушёл), но старые карточки на месте и скелетонов нет.
    await vi.waitFor(() => {
      expect(w.find('.opacity-40').exists()).toBe(true)
    })
    expect(w.findAll('[data-testid="product-card"]')).toHaveLength(2)
    expect(w.find('.animate-pulse').exists()).toBe(false)

    release?.()
    await vi.waitFor(() => {
      expect(w.findAll('[data-testid="product-card"]')).toHaveLength(1)
    })
    expect(w.find('.opacity-40').exists()).toBe(false)
  })

  it('запрашивает первую страницу с размером 12', async () => {
    await mountCatalog()
    await vi.waitFor(() => expect(vi.mocked(api.products)).toHaveBeenCalled())
    expect(vi.mocked(api.products).mock.calls[0][0]).toMatchObject({
      page: 1,
      page_size: 12,
      sort: 'newest',
    })
  })

  it('категория из URL уходит в запрос', async () => {
    const w = await mountCatalog('?category=kids')
    await vi.waitFor(() => expect(vi.mocked(api.products)).toHaveBeenCalled())
    expect(vi.mocked(api.products).mock.calls[0][0]?.category).toBe('kids')
    expect(w.find('[data-testid="reset-filters"]').exists()).toBe(true)
  })

  it('переключение категории обновляет URL и перезагружает список', async () => {
    const w = await mountCatalog()
    await vi.waitFor(() => expect(w.findAll('[data-testid="product-card"]')).toHaveLength(2))
    // Список радиокнопок появляется после загрузки категорий.
    await vi.waitFor(() => expect(w.findAll('input[name="category"]')).toHaveLength(3))

    const radios = w.findAll('input[name="category"]')
    const kids = radios[2]
    ;(kids.element as HTMLInputElement).checked = true
    await kids.trigger('change')

    await vi.waitFor(() => {
      expect(router.currentRoute.value.query.category).toBe('kids')
    })
    await vi.waitFor(() => {
      const calls = vi.mocked(api.products).mock.calls
      expect(calls.at(-1)?.[0]?.category).toBe('kids')
    })
  })

  it('чекбокс бренда добавляет его в query', async () => {
    const w = await mountCatalog()
    await vi.waitFor(() => expect(w.find('[data-testid="brand-Vibrato"]').exists()).toBe(true))

    const checkbox = w.find('[data-testid="brand-Vibrato"]')
    ;(checkbox.element as HTMLInputElement).checked = true
    await checkbox.trigger('change')

    await vi.waitFor(() => {
      expect(router.currentRoute.value.query.brands).toBe('Vibrato')
    })
  })

  it('поиск подставляет параметр search в URL', async () => {
    const w = await mountCatalog()
    await vi.waitFor(() => expect(w.find('[data-testid="search-input"]').exists()).toBe(true))

    await w.find('[data-testid="search-input"]').setValue('звуковая')
    await vi.waitFor(() => {
      expect(router.currentRoute.value.query.search).toBe('звуковая')
    })
  })

  it('показывает пустое состояние без товаров', async () => {
    vi.mocked(api.products).mockResolvedValue(makeProductList([]))
    const w = await mountCatalog()
    await vi.waitFor(() => {
      expect(w.text()).toContain('Ничего не нашлось')
    })
  })

  it('показывает ошибку 429 отдельным текстом', async () => {
    vi.mocked(api.products).mockRejectedValue(
      new ApiError(429, 'rate_limited', 'slow down'),
    )
    const w = await mountCatalog()
    await vi.waitFor(() => {
      expect(w.text()).toContain('Слишком много запросов')
    })
  })

  it('сброс фильтров очищает query', async () => {
    const w = await mountCatalog('?category=kids&search=x')
    await vi.waitFor(() => expect(w.find('[data-testid="reset-filters"]').exists()).toBe(true))

    await w.find('[data-testid="reset-filters"]').trigger('click')
    await vi.waitFor(() => {
      expect(router.currentRoute.value.query).toEqual({})
    })
  })

  it('пагинация эмитит смену страницы', async () => {
    vi.mocked(api.products).mockResolvedValue(
      makeProductList([makeProduct()], { total: 24, page: 1, total_pages: 2 }),
    )
    const w = await mountCatalog()
    await vi.waitFor(() => expect(w.find('nav[aria-label="Страницы каталога"]').exists()).toBe(true))

    const next = w.find('button[aria-label="Следующая страница"]')
    await next.trigger('click')
    await vi.waitFor(() => {
      expect(router.currentRoute.value.query.page).toBe('2')
    })
  })
})
