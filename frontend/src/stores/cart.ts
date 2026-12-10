// Корзина живёт в Pinia и переживает перезагрузку (localStorage).

import { computed, ref, watchEffect } from 'vue'
import { defineStore } from 'pinia'

import type { Product } from '@/types'

export interface CartLine {
  slug: string
  name: string
  brand: string
  category_slug: string
  price_cents: number
  quantity: number
  stock: number
}

const STORAGE_KEY = 'penka.cart'

// Зеркалит MaxItemQuantity бэкенда.
const MAX_QUANTITY = 20

function load(): CartLine[] {
  try {
    const raw = localStorage.getItem(STORAGE_KEY)
    if (!raw) return []
    const parsed: unknown = JSON.parse(raw)
    if (!Array.isArray(parsed)) return []
    return parsed.filter(
      (l): l is CartLine =>
        typeof l === 'object' && l !== null && typeof (l as CartLine).slug === 'string',
    )
  } catch {
    return []
  }
}

export const useCartStore = defineStore('cart', () => {
  const lines = ref<CartLine[]>(load())

  watchEffect(() => {
    try {
      localStorage.setItem(STORAGE_KEY, JSON.stringify(lines.value))
    } catch {
      // Приватный режим или переполнение — корзина останется в памяти.
    }
  })

  const count = computed(() => lines.value.reduce((sum, l) => sum + l.quantity, 0))

  const totalCents = computed(() =>
    lines.value.reduce((sum, l) => sum + l.price_cents * l.quantity, 0),
  )

  const isEmpty = computed(() => lines.value.length === 0)

  function add(product: Product, quantity = 1): void {
    const clamped = Math.min(Math.max(quantity, 1), product.stock, MAX_QUANTITY)
    if (clamped <= 0) return
    const existing = lines.value.find((l) => l.slug === product.slug)
    if (existing) {
      existing.quantity = Math.min(existing.quantity + quantity, product.stock, MAX_QUANTITY)
    } else {
      lines.value.push({
        slug: product.slug,
        name: product.name,
        brand: product.brand,
        category_slug: product.category_slug,
        price_cents: product.price_cents,
        quantity: clamped,
        stock: product.stock,
      })
    }
  }

  function setQuantity(slug: string, quantity: number): void {
    const line = lines.value.find((l) => l.slug === slug)
    if (!line) return
    if (quantity <= 0) {
      remove(slug)
      return
    }
    line.quantity = Math.min(quantity, line.stock, MAX_QUANTITY)
  }

  function remove(slug: string): void {
    lines.value = lines.value.filter((l) => l.slug !== slug)
  }

  function clear(): void {
    lines.value = []
  }

  function quantityOf(slug: string): number {
    return lines.value.find((l) => l.slug === slug)?.quantity ?? 0
  }

  return { lines, count, totalCents, isEmpty, add, setQuantity, remove, clear, quantityOf }
})
