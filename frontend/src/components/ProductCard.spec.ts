import { mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { beforeEach, describe, expect, it } from 'vitest'

import ProductCard from '@/components/ProductCard.vue'
import { useCartStore } from '@/stores/cart'
import { makeProduct } from '@/test/fixtures'
import { testStubs } from '@/test/stubs'

// Корзина персистится в localStorage: между тестами состояние чистое.
beforeEach(() => {
  localStorage.clear()
})

function mountCard(product = makeProduct()) {
  return {
    wrapper: mount(ProductCard, {
      props: { product },
      global: { plugins: [createPinia()], stubs: testStubs },
    }),
    product,
  }
}

describe('ProductCard', () => {
  it('показывает бренд, название и рейтинг', () => {
    const { wrapper } = mountCard()
    expect(wrapper.text()).toContain('Vibrato')
    expect(wrapper.text()).toContain('Vibrato Sonic One')
    expect(wrapper.text()).toContain('4,7')
    expect(wrapper.find('[data-testid="product-card"]').exists()).toBe(true)
  })

  it('показывает бейдж «Новинка» у нового товара', () => {
    const { wrapper } = mountCard(makeProduct({ is_new: true }))
    expect(wrapper.text()).toContain('Новинка')

    const old = mountCard(makeProduct({ is_new: false }))
    expect(old.wrapper.text()).not.toContain('Новинка')
  })

  it('блокирует кнопку и показывает остаток при stock = 0', () => {
    const { wrapper } = mountCard(makeProduct({ stock: 0 }))
    expect(wrapper.find('[data-testid="add-to-cart"]').attributes('disabled')).toBeDefined()
    expect(wrapper.text()).toContain('Нет в наличии')
  })

  it('показывает предупреждение о низком остатке', () => {
    const { wrapper } = mountCard(makeProduct({ stock: 3 }))
    expect(wrapper.text()).toContain('Осталось 3 шт.')
  })

  it('добавляет товар в корзину и показывает подтверждение', async () => {
    const { wrapper, product } = mountCard()
    await wrapper.find('[data-testid="add-to-cart"]').trigger('click')

    const cart = useCartStore()
    expect(cart.quantityOf(product.slug)).toBe(1)
    expect(wrapper.find('[data-testid="add-to-cart"]').text()).toBe('Добавлено ✓')
  })

  it('после добавления меняет подпись кнопки', async () => {
    const pinia = createPinia()
    const product = makeProduct()
    const options = { global: { plugins: [pinia], stubs: testStubs } }

    const first = mount(ProductCard, { props: { product }, ...options })
    await first.find('[data-testid="add-to-cart"]').trigger('click')

    const second = mount(ProductCard, { props: { product }, ...options })
    expect(second.find('[data-testid="add-to-cart"]').text()).toBe('Ещё в корзину')
  })

  it('не добавляет товар без остатка', async () => {
    const { wrapper } = mountCard(makeProduct({ stock: 0 }))
    await wrapper.find('[data-testid="add-to-cart"]').trigger('click')
    expect(useCartStore().isEmpty).toBe(true)
  })
})
