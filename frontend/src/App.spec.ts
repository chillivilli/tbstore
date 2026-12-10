// Интеграционный тест каркаса: шапка, подвал, тема, счётчик корзины.

import { mount, type VueWrapper } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

vi.mock('@/api/client', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@/api/client')>()
  return {
    ...actual,
    api: {
      categories: vi.fn().mockResolvedValue({ categories: [] }),
      brands: vi.fn().mockResolvedValue({ brands: [] }),
      products: vi.fn().mockResolvedValue({ items: [], total: 0, page: 1, page_size: 12, total_pages: 0 }),
      product: vi.fn(),
      createOrder: vi.fn(),
      order: vi.fn(),
    },
  }
})

import App from '@/App.vue'
import router from '@/router'
import { useCartStore } from '@/stores/cart'
import { makeProduct } from '@/test/fixtures'

let wrapper: VueWrapper | undefined

beforeEach(() => {
  localStorage.clear()
  document.documentElement.dataset.theme = 'light'
})

afterEach(() => {
  wrapper?.unmount()
  wrapper = undefined
})

function mountApp(): VueWrapper {
  const pinia = createPinia()
  setActivePinia(pinia)
  wrapper = mount(App, { global: { plugins: [router, pinia] } })
  return wrapper
}

describe('App', () => {
  it('рендерит шапку и подвал', () => {
    const w = mountApp()
    expect(w.find('header').exists()).toBe(true)
    expect(w.find('footer').exists()).toBe(true)
    expect(w.text()).toContain('Пенка')
    expect(w.text()).toContain('© 2026 Пенка')
  })

  it('переключает тему и запоминает выбор', async () => {
    const w = mountApp()

    await w.find('[data-testid="theme-toggle"]').trigger('click')
    expect(document.documentElement.dataset.theme).toBe('dark')
    expect(localStorage.getItem('penka.theme')).toBe('dark')

    await w.find('[data-testid="theme-toggle"]').trigger('click')
    expect(document.documentElement.dataset.theme).toBe('light')
  })

  it('показывает счётчик корзины в шапке', async () => {
    const w = mountApp()
    expect(w.find('[data-testid="cart-count"]').exists()).toBe(false)

    useCartStore().add(makeProduct({ stock: 10 }), 2)
    await w.vm.$nextTick()

    expect(w.find('[data-testid="cart-count"]').text()).toBe('2')
  })

  it('содержит skip-link к основному содержимому', () => {
    const w = mountApp()
    expect(w.find('a[href="#main"]').exists()).toBe(true)
    expect(w.find('#main').exists()).toBe(true)
  })
})
