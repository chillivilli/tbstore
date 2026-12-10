import { nextTick } from 'vue'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it } from 'vitest'

import { useCartStore } from '@/stores/cart'
import { makeProduct } from '@/test/fixtures'

beforeEach(() => {
  localStorage.clear()
  setActivePinia(createPinia())
})

describe('cart store', () => {
  it('стартует пустой', () => {
    const cart = useCartStore()
    expect(cart.isEmpty).toBe(true)
    expect(cart.count).toBe(0)
    expect(cart.totalCents).toBe(0)
  })

  it('добавляет товар и считает итог', () => {
    const cart = useCartStore()
    cart.add(makeProduct({ price_cents: 100000, stock: 10 }))
    cart.add(makeProduct({ slug: 'second', name: 'Second', price_cents: 50000, stock: 10 }), 2)

    expect(cart.count).toBe(3)
    expect(cart.totalCents).toBe(200000)
    expect(cart.quantityOf('vibrato-sonic-one')).toBe(1)
  })

  it('ограничивает количество остатком на складе', () => {
    const cart = useCartStore()
    cart.add(makeProduct({ stock: 3 }), 10)
    expect(cart.quantityOf('vibrato-sonic-one')).toBe(3)
  })

  it('ограничивает количеством 20 даже при большом складе', () => {
    const cart = useCartStore()
    cart.add(makeProduct({ stock: 100 }), 25)
    expect(cart.quantityOf('vibrato-sonic-one')).toBe(20)
  })

  it('накапливает количество при повторном добавлении', async () => {
    const cart = useCartStore()
    const product = makeProduct({ stock: 10 })
    cart.add(product, 2)
    cart.add(product, 3)
    expect(cart.quantityOf('vibrato-sonic-one')).toBe(5)
    await nextTick()
  })

  it('не добавляет товар без остатка', () => {
    const cart = useCartStore()
    cart.add(makeProduct({ stock: 0 }))
    expect(cart.isEmpty).toBe(true)
  })

  it('меняет количество и удаляет при нуле', () => {
    const cart = useCartStore()
    cart.add(makeProduct({ stock: 10 }), 2)

    cart.setQuantity('vibrato-sonic-one', 5)
    expect(cart.quantityOf('vibrato-sonic-one')).toBe(5)

    cart.setQuantity('vibrato-sonic-one', 0)
    expect(cart.isEmpty).toBe(true)

    cart.setQuantity('missing-slug', 3)
    expect(cart.isEmpty).toBe(true)
  })

  it('ограничивает изменение количества складом', () => {
    const cart = useCartStore()
    cart.add(makeProduct({ stock: 4 }), 4)
    cart.setQuantity('vibrato-sonic-one', 9)
    expect(cart.quantityOf('vibrato-sonic-one')).toBe(4)
  })

  it('удаляет позицию и очищает корзину', () => {
    const cart = useCartStore()
    cart.add(makeProduct({ stock: 10 }))
    cart.add(makeProduct({ slug: 'x', name: 'X', stock: 10 }))

    cart.remove('vibrato-sonic-one')
    expect(cart.count).toBe(1)

    cart.clear()
    expect(cart.isEmpty).toBe(true)
  })

  it('сохраняет корзину в localStorage и восстанавливает', async () => {
    const cart = useCartStore()
    cart.add(makeProduct({ stock: 10 }), 2)
    await nextTick()

    const raw = localStorage.getItem('penka.cart')
    expect(raw).toBeTruthy()
    expect(JSON.parse(raw as string)[0].slug).toBe('vibrato-sonic-one')

    // Новый стор читает сохранённое состояние.
    setActivePinia(createPinia())
    const restored = useCartStore()
    expect(restored.count).toBe(2)
  })

  it('переживает повреждённые данные в localStorage', () => {
    localStorage.setItem('penka.cart', '{сломанный json')
    setActivePinia(createPinia())
    expect(useCartStore().isEmpty).toBe(true)

    localStorage.setItem('penka.cart', '[1, 2, "три"]')
    setActivePinia(createPinia())
    expect(useCartStore().isEmpty).toBe(true)
  })
})
