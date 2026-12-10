<script setup lang="ts">
// Корзина: позиции, количество, удаление, итог и переход к оформлению.

import { computed, ref } from 'vue'

import BrushIllustration from '@/components/BrushIllustration.vue'
import EmptyState from '@/components/EmptyState.vue'
import QuantityStepper from '@/components/QuantityStepper.vue'
import { useCartStore, type CartLine } from '@/stores/cart'
import { formatPrice, plural } from '@/utils/format'
import type { BrushVariant } from '@/types'

const cart = useCartStore()

const confirmingClear = ref(false)

const totalLabel = computed(() => formatPrice(cart.totalCents))

function variantFor(slug: string): BrushVariant {
  return slug === 'electric' || slug === 'manual' || slug === 'kids' || slug === 'eco'
    ? slug
    : 'manual'
}

function lineTotal(line: CartLine): number {
  return line.price_cents * line.quantity
}

function onQuantity(line: CartLine, value: number): void {
  cart.setQuantity(line.slug, value)
}

function clearCart(): void {
  cart.clear()
  confirmingClear.value = false
}
</script>

<template>
  <div class="page py-10">
    <h1 class="text-h2">Корзина</h1>

    <EmptyState
      v-if="cart.isEmpty"
      title="Корзина пуста"
      text="Выберите щётку в каталоге: электрическую, ручную, детскую или бамбуковую."
      class="mt-8"
    >
      <RouterLink to="/catalog" class="btn btn-primary btn-md mt-2">В каталог</RouterLink>
    </EmptyState>

    <div v-else class="mt-6 grid gap-8 lg:grid-cols-[1fr_320px]">
      <section class="card px-5" aria-label="Позиции корзины">
        <ul>
          <li
            v-for="line in cart.lines"
            :key="line.slug"
            class="flex flex-wrap items-center gap-4 border-b border-line/70 py-4 last:border-b-0"
            data-testid="cart-line"
          >
            <RouterLink
              :to="`/products/${line.slug}`"
              class="flex h-20 w-16 shrink-0 items-end justify-center overflow-hidden rounded-field bg-brand-soft"
            >
              <BrushIllustration :variant="variantFor(line.category_slug)" class="h-16 w-auto" />
            </RouterLink>

            <div class="min-w-40 flex-1">
              <RouterLink :to="`/products/${line.slug}`" class="link font-semibold">
                {{ line.name }}
              </RouterLink>
              <p class="mt-0.5 text-xs text-muted">
                {{ line.brand }} · {{ formatPrice(line.price_cents) }} / шт.
              </p>
            </div>

            <QuantityStepper
              :model-value="line.quantity"
              :max="Math.min(line.stock, 20)"
              small
              :data-testid="`qty-${line.slug}`"
              @update:model-value="onQuantity(line, $event)"
            />

            <span class="w-24 text-right font-bold" data-testid="line-total">
              {{ formatPrice(lineTotal(line)) }}
            </span>

            <button
              type="button"
              class="btn btn-ghost h-8 w-8 p-0 text-lg"
              :aria-label="`Удалить ${line.name} из корзины`"
              @click="cart.remove(line.slug)"
            >
              ×
            </button>
          </li>
        </ul>
      </section>

      <aside class="card h-fit space-y-4 p-5 lg:sticky lg:top-24" aria-label="Итог заказа">
        <h2 class="font-bold">Итого</h2>
        <p class="text-sm text-muted">
          {{ plural(cart.count, ['товар', 'товара', 'товаров']) }}
        </p>
        <p class="text-2xl font-extrabold tracking-tight" data-testid="cart-total">
          {{ totalLabel }}
        </p>
        <RouterLink to="/checkout" class="btn btn-primary btn-lg w-full" data-testid="go-checkout">
          Оформить заказ
        </RouterLink>
        <button
          v-if="!confirmingClear"
          type="button"
          class="btn btn-ghost btn-sm w-full"
          @click="confirmingClear = true"
        >
          Очистить корзину
        </button>
        <div v-else class="flex gap-2">
          <button type="button" class="btn btn-secondary btn-sm flex-1" @click="clearCart">
            Да, очистить
          </button>
          <button type="button" class="btn btn-ghost btn-sm flex-1" @click="confirmingClear = false">
            Отмена
          </button>
        </div>
      </aside>
    </div>
  </div>
</template>
