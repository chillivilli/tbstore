import { mount, type VueWrapper } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'

import CartPage from '@/pages/CartPage.vue'
import QuantityStepper from '@/components/QuantityStepper.vue'
import { useCartStore } from '@/stores/cart'
import { makeProduct } from '@/test/fixtures'
import { testStubs } from '@/test/stubs'

let wrapper: VueWrapper | undefined
let pinia: ReturnType<typeof createPinia>

beforeEach(() => {
  localStorage.clear()
  pinia = createPinia()
  setActivePinia(pinia)
})

afterEach(() => {
  wrapper?.unmount()
  wrapper = undefined
})

function mountCart(): VueWrapper {
  wrapper = mount(CartPage, { global: { plugins: [pinia], stubs: testStubs } })
  return wrapper
}

describe('CartPage', () => {
  it('показывает пустое состояние', () => {
    const w = mountCart()
    expect(w.text()).toContain('Корзина пуста')
    expect(w.text()).toContain('В каталог')
  })

  it('рендерит позицию и итог', () => {
    useCartStore().add(makeProduct({ price_cents: 100000, stock: 10 }), 2)
    const w = mountCart()

    expect(w.findAll('[data-testid="cart-line"]')).toHaveLength(1)
    expect(w.text()).toContain('2 товара')
    expect(w.find('[data-testid="cart-total"]').text()).toContain('₽')
    expect(w.find('[data-testid="line-total"]').text()).toContain('₽')
  })

  it('изменение количества пересчитывает итог', async () => {
    useCartStore().add(makeProduct({ price_cents: 100000, stock: 10 }), 1)
    const w = mountCart()

    const stepper = w.findComponent(QuantityStepper)
    stepper.vm.$emit('update:modelValue', 3)
    await w.vm.$nextTick()

    expect(useCartStore().quantityOf('vibrato-sonic-one')).toBe(3)
    expect(w.text()).toContain('3 товара')
  })

  it('удаляет позицию крестиком', async () => {
    useCartStore().add(makeProduct({ stock: 10 }))
    const w = mountCart()

    await w.find('button[aria-label^="Удалить"]').trigger('click')

    expect(useCartStore().isEmpty).toBe(true)
    expect(w.text()).toContain('Корзина пуста')
  })

  it('очищает корзину через подтверждение', async () => {
    useCartStore().add(makeProduct({ stock: 10 }))
    const w = mountCart()

    await w.findAll('button').find((b) => b.text() === 'Очистить корзину')!.trigger('click')
    expect(w.text()).toContain('Да, очистить')

    await w.findAll('button').find((b) => b.text() === 'Да, очистить')!.trigger('click')
    expect(useCartStore().isEmpty).toBe(true)
  })

  it('отмена очистки скрывает подтверждение', async () => {
    useCartStore().add(makeProduct({ stock: 10 }))
    const w = mountCart()

    await w.findAll('button').find((b) => b.text() === 'Очистить корзину')!.trigger('click')
    await w.findAll('button').find((b) => b.text() === 'Отмена')!.trigger('click')

    expect(w.text()).not.toContain('Да, очистить')
    expect(useCartStore().count).toBe(1)
  })
})
