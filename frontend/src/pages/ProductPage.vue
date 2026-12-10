<script setup lang="ts">
// Страница товара: иллюстрация, характеристики, количество, покупка.

import { computed, onScopeDispose, ref, watch } from 'vue'

import BrushIllustration from '@/components/BrushIllustration.vue'
import EmptyState from '@/components/EmptyState.vue'
import PriceTag from '@/components/PriceTag.vue'
import QuantityStepper from '@/components/QuantityStepper.vue'
import RatingStars from '@/components/RatingStars.vue'
import { ApiError, api } from '@/api/client'
import { useCartStore } from '@/stores/cart'
import type { BrushVariant, Category, Product } from '@/types'

const props = defineProps<{ slug: string }>()

const cart = useCartStore()

const product = ref<Product | null>(null)
const categories = ref<Category[]>([])
const loading = ref(true)
const notFound = ref(false)
const error = ref('')
const quantity = ref(1)
const justAdded = ref(false)
let addTimer: ReturnType<typeof setTimeout> | undefined

onScopeDispose(() => clearTimeout(addTimer))

// Имя категории для хлебных крошек; фолбэк — слаг.
const categoryName = computed(
  () =>
    categories.value.find((c) => c.slug === product.value?.category_slug)?.name ??
    product.value?.category_slug ??
    '',
)

function variantFor(slug: string): BrushVariant {
  return slug === 'electric' || slug === 'manual' || slug === 'kids' || slug === 'eco'
    ? slug
    : 'manual'
}

const maxQuantity = computed(() => Math.min(product.value?.stock ?? 1, 20))

const stockNote = computed(() => {
  const stock = product.value?.stock ?? 0
  if (stock <= 0) return { text: 'Нет в наличии', className: 'text-muted' }
  if (stock <= 5) return { text: `Осталось ${stock} шт.`, className: 'text-amber' }
  return { text: 'В наличии', className: 'text-muted' }
})

async function load(): Promise<void> {
  loading.value = true
  notFound.value = false
  error.value = ''
  quantity.value = 1
  try {
    const [prod, cats] = await Promise.all([
      api.product(props.slug),
      api.categories().catch(() => ({ categories: [] as Category[] })),
    ])
    product.value = prod
    categories.value = cats.categories
  } catch (e) {
    product.value = null
    if (e instanceof ApiError && e.status === 404) notFound.value = true
    else error.value = 'Не удалось загрузить товар'
  } finally {
    loading.value = false
  }
}

function addToCart(): void {
  if (!product.value || product.value.stock <= 0) return
  cart.add(product.value, quantity.value)
  justAdded.value = true
  clearTimeout(addTimer)
  addTimer = setTimeout(() => {
    justAdded.value = false
  }, 1500)
}

watch(() => props.slug, load, { immediate: true })
</script>

<template>
  <div class="page py-10">
    <nav aria-label="Хлебные крошки" class="text-sm text-muted">
      <RouterLink to="/catalog" class="link">Каталог</RouterLink>
      <template v-if="product">
        <span aria-hidden="true"> / </span>
        <RouterLink :to="`/catalog?category=${product.category_slug}`" class="link">
          {{ categoryName }}
        </RouterLink>
        <span aria-hidden="true"> / </span>
        <span class="text-ink">{{ product.name }}</span>
      </template>
    </nav>

    <EmptyState v-if="notFound" title="Товар не найден" text="Возможно, он закончился или ссылка устарела." class="mt-8">
      <RouterLink to="/catalog" class="btn btn-primary btn-md mt-2">В каталог</RouterLink>
    </EmptyState>

    <EmptyState v-else-if="error" title="Ошибка загрузки" :text="error" class="mt-8">
      <button type="button" class="btn btn-primary btn-md mt-2" @click="load">Повторить</button>
    </EmptyState>

    <div v-else-if="loading" class="mt-8 grid gap-10 lg:grid-cols-2" aria-busy="true">
      <div class="h-96 animate-pulse rounded-card bg-brand-soft/60"></div>
      <div class="space-y-4">
        <div class="h-4 w-24 animate-pulse rounded-full bg-line"></div>
        <div class="h-8 w-4/5 animate-pulse rounded-full bg-line"></div>
        <div class="h-4 w-40 animate-pulse rounded-full bg-line"></div>
        <div class="h-6 w-32 animate-pulse rounded-full bg-line"></div>
      </div>
    </div>

    <article v-else-if="product" class="mt-8 grid gap-10 lg:grid-cols-2" data-testid="product-page">
      <div class="relative flex items-end justify-center overflow-hidden rounded-card bg-brand-soft p-8">
        <span class="bristles absolute top-6 right-8 h-3 w-24 text-brand" aria-hidden="true"></span>
        <BrushIllustration
          :variant="variantFor(product.category_slug)"
          :color="product.color"
          class="h-80 w-auto"
        />
      </div>

      <div class="flex flex-col gap-5">
        <div>
          <p class="text-sm font-medium text-muted">{{ product.brand }}</p>
          <h1 class="mt-1 text-3xl font-extrabold tracking-tight">{{ product.name }}</h1>
          <div class="mt-2">
            <RatingStars :rating="product.rating" :reviews="product.reviews_count" show-value />
          </div>
        </div>

        <PriceTag :price-cents="product.price_cents" :old-price-cents="product.old_price_cents" />

        <p class="text-sm font-medium" :class="stockNote.className" data-testid="stock-note">
          {{ stockNote.text }}
        </p>

        <p class="leading-relaxed text-muted">{{ product.description }}</p>

        <ul v-if="product.features.length" class="grid gap-2 sm:grid-cols-2">
          <li v-for="feature in product.features" :key="feature" class="flex items-start gap-2 text-sm">
            <span class="mt-0.5 text-brand" aria-hidden="true">✓</span>
            {{ feature }}
          </li>
        </ul>

        <div class="mt-auto flex flex-wrap items-center gap-3 pt-2">
          <QuantityStepper
            v-model="quantity"
            :max="maxQuantity"
            data-testid="quantity"
          />
          <button
            v-if="!justAdded"
            type="button"
            class="btn btn-primary btn-lg flex-1 sm:flex-none sm:px-10"
            :disabled="product.stock <= 0"
            data-testid="add-to-cart"
            @click="addToCart"
          >
            {{ product.stock > 0 ? 'В корзину' : 'Нет в наличии' }}
          </button>
          <RouterLink
            v-else
            to="/cart"
            class="btn btn-primary btn-lg flex-1 sm:flex-none sm:px-10"
            data-testid="go-to-cart"
          >
            Перейти в корзину ✓
          </RouterLink>
        </div>
      </div>
    </article>
  </div>
</template>
