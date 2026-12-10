<script setup lang="ts">
// Каталог: фильтры и сортировка живут в URL query — состояния можно
// поделиться и вернуть назад кнопкой браузера.

import { computed, onMounted, onScopeDispose, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import EmptyState from '@/components/EmptyState.vue'
import Pagination from '@/components/Pagination.vue'
import ProductCard from '@/components/ProductCard.vue'
import SkeletonCard from '@/components/SkeletonCard.vue'
import { ApiError, api } from '@/api/client'
import { plural } from '@/utils/format'
import type { Category, ProductList, ProductQuery, SortOption } from '@/types'

const route = useRoute()
const router = useRouter()

const SORT_OPTIONS: { value: SortOption; label: string }[] = [
  { value: 'newest', label: 'Сначала новые' },
  { value: 'popular', label: 'По популярности' },
  { value: 'price_asc', label: 'Сначала дешёвые' },
  { value: 'price_desc', label: 'Сначала дорогие' },
  { value: 'rating', label: 'С высоким рейтингом' },
]

const PAGE_SIZE = 12

function str(value: unknown): string {
  return typeof value === 'string' ? value : ''
}

function brandsFrom(value: unknown): string[] {
  const raw = str(value)
  return raw ? raw.split(',').map((b) => b.trim()).filter(Boolean) : []
}

function sortFrom(query: Record<string, unknown>): SortOption {
  const value = str(query.sort) as SortOption
  return SORT_OPTIONS.some((o) => o.value === value) ? value : 'newest'
}

function pageFrom(query: Record<string, unknown>): number {
  const parsed = Number.parseInt(str(query.page), 10)
  return Number.isNaN(parsed) || parsed < 1 ? 1 : parsed
}

// Состояние формы (синхронизируется с URL в обе стороны).
const searchInput = ref(str(route.query.search))
const minPriceInput = ref(str(route.query.min_price))
const maxPriceInput = ref(str(route.query.max_price))
const selectedBrands = ref<string[]>(brandsFrom(route.query.brands))
const inStockOnly = ref(route.query.in_stock === 'true')
const filtersOpen = ref(false)

const categorySlug = computed(() => str(route.query.category))
const sortOption = computed(() => sortFrom(route.query))
const page = computed(() => pageFrom(route.query))

const categories = ref<Category[]>([])
const brands = ref<string[]>([])

const list = ref<ProductList | null>(null)
const loading = ref(true)
const error = ref('')
let requestToken = 0

// Скелетоны — только первая загрузка. Дальше старые карточки остаются на
// месте (stale-while-revalidate): сетка лишь слегка гаснет, пока приходит
// новый ответ, — никакой вспышки пустых карточек и скачков вёрстки.
const initialLoading = computed(() => loading.value && list.value === null)
const refreshing = computed(() => loading.value && list.value !== null)

// Полоска загрузки появляется, только если ответ затянулся: при ~2 мс из
// кеша она не успеет мелькнуть и не будет дёргать глаз.
const showBar = ref(false)
let barTimer: ReturnType<typeof setTimeout> | undefined
watch(refreshing, (value) => {
  clearTimeout(barTimer)
  if (value) barTimer = setTimeout(() => { showBar.value = true }, 150)
  else showBar.value = false
})

// URL → форма.
watch(
  () => route.query,
  (query) => {
    searchInput.value = str(query.search)
    minPriceInput.value = str(query.min_price)
    maxPriceInput.value = str(query.max_price)
    selectedBrands.value = brandsFrom(query.brands)
    inStockOnly.value = query.in_stock === 'true'
  },
)

// Форма → URL. Пустые значения выносятся из query, страница сбрасывается на 1.
function updateQuery(patch: Record<string, string | undefined>, resetPage = true): void {
  const query: Record<string, string> = {}
  for (const [key, value] of Object.entries(route.query)) {
    if (typeof value === 'string') query[key] = value
  }
  for (const [key, value] of Object.entries(patch)) {
    if (value === undefined || value === '') delete query[key]
    else query[key] = value
  }
  if (resetPage) delete query.page
  void router.replace({ query })
}

// Отложенный поиск и цены, чтобы не дёргать API на каждый символ.
let searchTimer: ReturnType<typeof setTimeout> | undefined
watch(searchInput, (value) => {
  clearTimeout(searchTimer)
  searchTimer = setTimeout(() => updateQuery({ search: value.trim() || undefined }), 400)
})

let priceTimer: ReturnType<typeof setTimeout> | undefined
function onPriceInput(): void {
  clearTimeout(priceTimer)
  priceTimer = setTimeout(() => {
    updateQuery({
      min_price: minPriceInput.value || undefined,
      max_price: maxPriceInput.value || undefined,
    })
  }, 400)
}

function toggleCategory(slug: string): void {
  updateQuery({ category: slug || undefined })
}

function toggleBrand(brand: string, checked: boolean): void {
  const next = checked
    ? [...selectedBrands.value, brand]
    : selectedBrands.value.filter((b) => b !== brand)
  selectedBrands.value = next
  updateQuery({ brands: next.length ? next.join(',') : undefined })
}

function toggleInStock(checked: boolean): void {
  inStockOnly.value = checked
  updateQuery({ in_stock: checked ? 'true' : undefined })
}

function changeSort(value: SortOption): void {
  updateQuery({ sort: value === 'newest' ? undefined : value })
}

function changePage(next: number): void {
  updateQuery({ page: String(next) }, false)
  window.scrollTo({ top: 0, behavior: 'smooth' })
}

function resetFilters(): void {
  void router.replace({ query: {} })
}

const hasFilters = computed(
  () =>
    categorySlug.value !== '' ||
    str(route.query.search) !== '' ||
    brandsFrom(route.query.brands).length > 0 ||
    str(route.query.min_price) !== '' ||
    str(route.query.max_price) !== '' ||
    route.query.in_stock === 'true',
)

async function load(): Promise<void> {
  const token = ++requestToken
  loading.value = true
  error.value = ''
  const query: ProductQuery = {
    category: categorySlug.value || undefined,
    search: str(route.query.search) || undefined,
    brands: brandsFrom(route.query.brands),
    min_price: Number.parseInt(str(route.query.min_price), 10) || undefined,
    max_price: Number.parseInt(str(route.query.max_price), 10) || undefined,
    in_stock: route.query.in_stock === 'true',
    sort: sortOption.value,
    page: page.value,
    page_size: PAGE_SIZE,
  }
  try {
    const data = await api.products(query)
    if (token !== requestToken) return
    list.value = data
  } catch (e) {
    if (token !== requestToken) return
    error.value =
      e instanceof ApiError && e.status === 429
        ? 'Слишком много запросов — подождите секунду и повторите'
        : 'Не удалось загрузить товары'
    list.value = null
  } finally {
    if (token === requestToken) loading.value = false
  }
}

watch(() => route.query, load, { immediate: true })

onMounted(async () => {
  try {
    const [cats, br] = await Promise.all([api.categories(), api.brands()])
    categories.value = cats.categories
    brands.value = br.brands
  } catch {
    // Фильтры останутся пустыми — каталог продолжает работать.
  }
})

onScopeDispose(() => {
  clearTimeout(searchTimer)
  clearTimeout(priceTimer)
  clearTimeout(barTimer)
})
</script>

<template>
  <div class="page py-10">
    <div class="flex flex-wrap items-end justify-between gap-4">
      <div>
        <h1 class="text-h2">Каталог</h1>
        <p v-if="list" class="mt-1 text-sm text-muted" data-testid="results-count">
          Найдено: {{ plural(list.total, ['товар', 'товара', 'товаров']) }}
        </p>
      </div>
      <button
        type="button"
        class="btn btn-secondary btn-md lg:hidden"
        :aria-expanded="filtersOpen"
        @click="filtersOpen = !filtersOpen"
      >
        Фильтры
      </button>
    </div>

    <div class="mt-8 grid gap-8 lg:grid-cols-[264px_1fr]">
      <!-- Фильтры -->
      <aside
        class="space-y-6"
        :class="filtersOpen ? 'block' : 'hidden lg:block'"
        aria-label="Фильтры каталога"
      >
        <div class="card space-y-3 p-4">
          <label class="field-label" for="catalog-search">Поиск</label>
          <input
            id="catalog-search"
            v-model="searchInput"
            type="search"
            class="field"
            placeholder="Например, «звуковая»"
            data-testid="search-input"
          />
        </div>

        <fieldset class="card space-y-2 p-4">
          <legend class="px-1 text-sm font-bold">Категория</legend>
          <label class="flex cursor-pointer items-center gap-2.5 text-sm">
            <input
              type="radio"
              name="category"
              class="h-4 w-4 accent-[var(--color-brand)]"
              :checked="categorySlug === ''"
              @change="toggleCategory('')"
            />
            Все категории
          </label>
          <label v-for="cat in categories" :key="cat.slug" class="flex cursor-pointer items-center gap-2.5 text-sm">
            <input
              type="radio"
              name="category"
              class="h-4 w-4 accent-[var(--color-brand)]"
              :checked="categorySlug === cat.slug"
              :data-testid="`category-${cat.slug}`"
              @change="toggleCategory(cat.slug)"
            />
            {{ cat.name }}
          </label>
        </fieldset>

        <fieldset class="card space-y-2 p-4">
          <legend class="px-1 text-sm font-bold">Бренд</legend>
          <label v-for="brand in brands" :key="brand" class="flex cursor-pointer items-center gap-2.5 text-sm">
            <input
              type="checkbox"
              class="h-4 w-4 rounded accent-[var(--color-brand)]"
              :checked="selectedBrands.includes(brand)"
              :data-testid="`brand-${brand}`"
              @change="toggleBrand(brand, ($event.target as HTMLInputElement).checked)"
            />
            {{ brand }}
          </label>
        </fieldset>

        <fieldset class="card space-y-3 p-4">
          <legend class="px-1 text-sm font-bold">Цена, ₽</legend>
          <div class="flex items-center gap-2">
            <input
              v-model="minPriceInput"
              type="number"
              min="0"
              max="100000000"
              class="field"
              placeholder="от"
              aria-label="Цена от"
              data-testid="min-price"
              @input="onPriceInput"
            />
            <span class="text-muted">—</span>
            <input
              v-model="maxPriceInput"
              type="number"
              min="0"
              max="100000000"
              class="field"
              placeholder="до"
              aria-label="Цена до"
              data-testid="max-price"
              @input="onPriceInput"
            />
          </div>
          <label class="flex cursor-pointer items-center gap-2.5 text-sm">
            <input
              type="checkbox"
              class="h-4 w-4 rounded accent-[var(--color-brand)]"
              :checked="inStockOnly"
              data-testid="in-stock"
              @change="toggleInStock(($event.target as HTMLInputElement).checked)"
            />
            Только в наличии
          </label>
        </fieldset>

        <button
          v-if="hasFilters"
          type="button"
          class="btn btn-ghost btn-sm w-full"
          data-testid="reset-filters"
          @click="resetFilters"
        >
          Сбросить фильтры
        </button>
      </aside>

      <!-- Результаты -->
      <div>
        <div class="mb-5 flex items-center justify-between gap-3">
          <label class="flex items-center gap-2 text-sm text-muted" for="catalog-sort">
            Сортировка
            <select
              id="catalog-sort"
              class="field w-auto py-1.5 text-sm"
              :value="sortOption"
              data-testid="sort-select"
              @change="changeSort(($event.target as HTMLSelectElement).value as SortOption)"
            >
              <option v-for="opt in SORT_OPTIONS" :key="opt.value" :value="opt.value">
                {{ opt.label }}
              </option>
            </select>
          </label>
        </div>

        <div class="relative">
          <!-- Тонкая полоса загрузки: только для затянувшихся ответов. -->
          <div
            v-if="showBar"
            class="absolute -top-3 right-0 left-0 h-0.5 overflow-hidden rounded-full bg-line/70"
            aria-hidden="true"
          >
            <div class="loading-bar h-full w-2/5 rounded-full bg-brand"></div>
          </div>

          <div
            class="transition-opacity duration-200"
            :class="refreshing ? 'opacity-40' : 'opacity-100'"
          >
            <EmptyState v-if="error" title="Ошибка загрузки" :text="error">
              <button type="button" class="btn btn-primary btn-md mt-2" @click="load">Повторить</button>
            </EmptyState>

            <template v-else-if="list && list.items.length === 0">
              <EmptyState
                title="Ничего не нашлось"
                text="Попробуйте изменить запрос или сбросить фильтры."
              >
                <button
                  type="button"
                  class="btn btn-primary btn-md mt-2"
                  @click="resetFilters"
                >
                  Сбросить фильтры
                </button>
              </EmptyState>
            </template>

            <template v-else>
              <div
                class="grid gap-5 sm:grid-cols-2 xl:grid-cols-3"
                :aria-busy="loading"
                data-testid="product-grid"
              >
                <template v-if="initialLoading">
                  <SkeletonCard v-for="i in PAGE_SIZE" :key="i" />
                </template>
                <ProductCard v-for="p in list?.items ?? []" v-else :key="p.slug" :product="p" />
              </div>

              <div class="mt-10">
                <Pagination
                  v-if="list"
                  :page="list.page"
                  :total-pages="list.total_pages"
                  @change="changePage"
                />
              </div>
            </template>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
/* Индикативная полоса: движется туда-обратно, глобальный
   prefers-reduced-motion kill-switch её гасит. */
.loading-bar {
  animation: loading-bar-slide 1.1s ease-in-out infinite;
}

@keyframes loading-bar-slide {
  0% {
    transform: translateX(-100%);
  }
  100% {
    transform: translateX(250%);
  }
}
</style>
