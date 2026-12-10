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
import OrderPage from '@/pages/OrderPage.vue'
import router from '@/router'
import { makeOrder } from '@/test/fixtures'
import { testStubs } from '@/test/stubs'

const NUMBER = 'TB-261210-ABCDEF'
let wrapper: VueWrapper | undefined

beforeEach(async () => {
  localStorage.clear()
  vi.clearAllMocks()
  await router.push('/')
})

afterEach(() => {
  wrapper?.unmount()
  wrapper = undefined
})

async function mountOrder(number = NUMBER, url = `/orders/${NUMBER}?email=ivan@example.com`): Promise<VueWrapper> {
  await router.push(url)
  wrapper = mount(OrderPage, {
    props: { number },
    global: { plugins: [router, createPinia()], stubs: testStubs },
  })
  return wrapper
}

describe('OrderPage', () => {
  it('загружает заказ по номеру и email из ссылки', async () => {
    vi.mocked(api.order).mockResolvedValue(makeOrder())
    const w = await mountOrder()

    await vi.waitFor(() => expect(w.find('[data-testid="order-details"]').exists()).toBe(true))
    expect(w.text()).toContain(NUMBER)
    expect(w.find('[data-testid="order-status"]').text()).toBe('Новый')
    expect(w.text()).toContain('Картой онлайн')
    expect(w.text()).toContain('Иван Петров')
    expect(w.text()).toContain('Vibrato Sonic One')
    expect(vi.mocked(api.order).mock.calls[0]).toEqual([NUMBER, 'ivan@example.com'])
  })

  it('показывает способ оплаты при получении', async () => {
    vi.mocked(api.order).mockResolvedValue(makeOrder({ payment_method: 'cod' }))
    const w = await mountOrder()
    await vi.waitFor(() => expect(w.find('[data-testid="order-details"]').exists()).toBe(true))
    expect(w.text()).toContain('При получении')
  })

  it('берёт email из памяти браузера, если его нет в ссылке', async () => {
    localStorage.setItem('penka.lastOrder', JSON.stringify({ number: NUMBER, email: 'saved@example.com' }))
    vi.mocked(api.order).mockResolvedValue(makeOrder())
    await mountOrder(NUMBER, `/orders/${NUMBER}`)

    await vi.waitFor(() => {
      expect(vi.mocked(api.order).mock.calls[0]).toEqual([NUMBER, 'saved@example.com'])
    })
  })

  it('просит email, если он нигде не сохранён', async () => {
    const w = await mountOrder(NUMBER, `/orders/${NUMBER}`)
    await vi.waitFor(() => expect(w.find('[data-testid="track-email"]').exists()).toBe(true))

    await w.find('[data-testid="track-email"]').setValue('new@example.com')
    vi.mocked(api.order).mockResolvedValue(makeOrder())
    await w.find('form').trigger('submit')

    await vi.waitFor(() => {
      expect(vi.mocked(api.order).mock.calls.at(-1)).toEqual([NUMBER, 'new@example.com'])
    })
  })

  it('показывает 404 и позволяет ввести другие данные', async () => {
    vi.mocked(api.order).mockRejectedValue(new ApiError(404, 'not_found', 'order not found'))
    const w = await mountOrder()

    await vi.waitFor(() => expect(w.text()).toContain('Заказ не найден'))
    await w.find('button').trigger('click') // «Ввести другие данные»

    await vi.waitFor(() => expect(w.find('[data-testid="track-email"]').exists()).toBe(true))
  })

  it('показывает ошибку сети с повтором', async () => {
    vi.mocked(api.order).mockRejectedValue(new Error('network'))
    const w = await mountOrder()
    await vi.waitFor(() => expect(w.text()).toContain('Не удалось загрузить заказ'))

    vi.mocked(api.order).mockResolvedValue(makeOrder())
    await w.find('button').trigger('click') // «Повторить»
    await vi.waitFor(() => expect(w.find('[data-testid="order-details"]').exists()).toBe(true))
  })
})
