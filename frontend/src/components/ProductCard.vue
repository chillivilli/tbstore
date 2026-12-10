<script setup lang="ts">
// Карточка товара: иллюстрация, рейтинг, цена, быстрое добавление в корзину.

import { computed, onScopeDispose, ref } from 'vue'

import BrushIllustration from '@/components/BrushIllustration.vue'
import PriceTag from '@/components/PriceTag.vue'
import RatingStars from '@/components/RatingStars.vue'
import { useCartStore } from '@/stores/cart'
import type { BrushVariant, Product } from '@/types'

const props = defineProps<{ product: Product }>()

const cart = useCartStore()
const justAdded = ref(false)
let addTimer: ReturnType<typeof setTimeout> | undefined

onScopeDispose(() => clearTimeout(addTimer))

const VARIANTS: readonly string[] = ['electric', 'manual', 'kids', 'eco']

const variant = computed<BrushVariant>(() =>
  VARIANTS.includes(props.product.category_slug)
    ? (props.product.category_slug as BrushVariant)
    : 'manual',
)

const inCart = computed(() => cart.quantityOf(props.product.slug) > 0)

function addToCart(): void {
  if (props.product.stock <= 0) return
  cart.add(props.product)
  justAdded.value = true
  clearTimeout(addTimer)
  addTimer = setTimeout(() => {
    justAdded.value = false
  }, 1500)
}
</script>

<template>
  <article
    class="card group relative overflow-hidden transition-shadow duration-200 hover:shadow-pop"
    data-testid="product-card"
  >
    <RouterLink :to="`/products/${product.slug}`" class="block" :aria-label="product.name">
      <div class="relative flex h-52 items-end justify-center overflow-hidden bg-brand-soft">
        <BrushIllustration
          :variant="variant"
          :color="product.color"
          class="-mb-1 h-44 w-auto transition-transform duration-200 group-hover:-translate-y-1"
        />
        <span
          v-if="product.is_new"
          class="absolute top-3 left-3 rounded-full bg-brand px-2.5 py-1 text-xs font-bold text-on-brand"
        >
          Новинка
        </span>
        <span
          v-if="product.stock <= 0"
          class="absolute inset-0 flex items-center justify-center bg-surface/75 text-sm font-semibold text-muted"
        >
          Нет в наличии
        </span>
      </div>
    </RouterLink>

    <div class="space-y-2.5 p-4">
      <RouterLink :to="`/products/${product.slug}`" class="block">
        <p class="text-xs font-medium text-muted">{{ product.brand }}</p>
        <h3 class="mt-0.5 line-clamp-2 text-sm leading-snug font-semibold">{{ product.name }}</h3>
      </RouterLink>

      <RatingStars :rating="product.rating" :reviews="product.reviews_count" show-value />

      <div class="flex items-center justify-between gap-2 pt-0.5">
        <PriceTag :price-cents="product.price_cents" :old-price-cents="product.old_price_cents" />
      </div>

      <p
        v-if="product.stock > 0 && product.stock <= 5"
        class="text-xs font-medium text-amber"
      >
        Осталось {{ product.stock }} шт.
      </p>

      <button
        type="button"
        class="btn btn-primary btn-sm w-full"
        :disabled="product.stock <= 0"
        data-testid="add-to-cart"
        @click="addToCart"
      >
        {{ justAdded ? 'Добавлено ✓' : inCart ? 'Ещё в корзину' : 'В корзину' }}
      </button>
    </div>
  </article>
</template>
