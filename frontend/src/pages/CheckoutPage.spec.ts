import { mount, type VueWrapper } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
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
import CheckoutPage from '@/pages/CheckoutPage.vue'
import router from '@/router'
import { useCartStore } from '@/stores/cart'
import { makeOrder, makeProduct } from '@/test/fixtures'
import { testStubs } from '@/test/stubs'

let wrapper: VueWrapper | undefined
let pinia: ReturnType<typeof createPinia>

beforeEach(async () => {
  localStorage.clear()
  vi.clearAllMocks()
  pinia = createPinia()
  setActivePinia(pinia)
  useCartStore().add(makeProduct({ price_cents: 100000, stock: 10 }), 2)
  await router.push('/')
})

afterEach(() => {
  wrapper?.unmount()
  wrapper = undefined
})

function mountCheckout(): VueWrapper {
  wrapper = mount(CheckoutPage, {
    global: { plugins: [router, pinia], stubs: testStubs },
  })
  return wrapper
}

async function fillForm(w: VueWrapper, overrides: Record<string, string> = {}): Promise<void> {
  const values = {
    name: 'Иван Петров',
    email: 'ivan@example.com',
    phone: '',
    address: 'Москва, Тверская улица, 1',
    comment: '',
    ...overrides,
  }
  for (const [testid, value] of Object.entries(values)) {
    await w.find(`[data-testid="field-${testid}"]`).setValue(value)
  }
}

describe('CheckoutPage', () => {
  it('редиректит в корзину при пустой корзине', async () => {
    useCartStore().clear()
    mountCheckout()
    await vi.waitFor(() => {
      expect(router.currentRoute.value.name).toBe('cart')
    })
  })

  it('показывает клиентские ошибки валидации', async () => {
    const w = mountCheckout()
    // happy-dom не синтезирует submit по клику — отправляем форму напрямую.
    await w.find('form').trigger('submit')

    expect(w.text()).toContain('Имя должно быть от 2 до 100 символов')
    expect(w.text()).toContain('Укажите email')
    expect(w.find('[data-testid="field-email"]').attributes('aria-invalid')).toBe('true')
    expect(vi.mocked(api.createOrder)).not.toHaveBeenCalled()
  })

  it('создаёт заказ и уводит на страницу заказа', async () => {
    vi.mocked(api.createOrder).mockResolvedValue(makeOrder())
    const w = mountCheckout()
    await fillForm(w)

    // happy-dom не синтезирует submit по клику — отправляем форму напрямую.
    await w.find('form').trigger('submit')

    expect(vi.mocked(api.createOrder)).toHaveBeenCalledOnce()
    const payload = vi.mocked(api.createOrder).mock.calls[0][0]
    expect(payload.customer.email).toBe('ivan@example.com')
    expect(payload.items).toEqual([{ product_slug: 'vibrato-sonic-one', quantity: 2 }])
    expect(payload.payment_method).toBe('card')

    await vi.waitFor(() => {
      expect(router.currentRoute.value.name).toBe('order')
      expect(router.currentRoute.value.params.number).toBe('TB-261210-ABCDEF')
      expect(router.currentRoute.value.query.email).toBe('ivan@example.com')
    })
    expect(useCartStore().isEmpty).toBe(true)
    expect(localStorage.getItem('penka.lastOrder')).toContain('TB-261210-ABCDEF')
  })

  it('возвращает ошибки валидации API на поля формы', async () => {
    vi.mocked(api.createOrder).mockRejectedValue(
      new ApiError(400, 'validation_error', 'bad', [
        { field: 'customer.name', message: 'слишком короткое имя' },
      ]),
    )
    const w = mountCheckout()
    await fillForm(w)
    // happy-dom не синтезирует submit по клику — отправляем форму напрямую.
    await w.find('form').trigger('submit')

    await vi.waitFor(() => {
      expect(w.text()).toContain('слишком короткое имя')
    })
  })

  it('показывает баннер при нехватке товара', async () => {
    vi.mocked(api.createOrder).mockRejectedValue(
      new ApiError(409, 'out_of_stock', 'product x: requested 5, available 2'),
    )
    const w = mountCheckout()
    await fillForm(w)
    // happy-dom не синтезирует submit по клику — отправляем форму напрямую.
    await w.find('form').trigger('submit')

    await vi.waitFor(() => {
      expect(w.find('[data-testid="api-error"]').text()).toContain('закончилась')
    })
  })

  it('выбирает способ оплаты при получении', async () => {
    vi.mocked(api.createOrder).mockResolvedValue(makeOrder({ payment_method: 'cod' }))
    const w = mountCheckout()
    await fillForm(w)

    const cod = w.find('[data-testid="payment-cod"]')
    ;(cod.element as HTMLInputElement).checked = true
    await cod.trigger('change')

    // happy-dom не синтезирует submit по клику — отправляем форму напрямую.
    await w.find('form').trigger('submit')
    await vi.waitFor(() => {
      expect(vi.mocked(api.createOrder).mock.calls[0][0].payment_method).toBe('cod')
    })
  })
})
