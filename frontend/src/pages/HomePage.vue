<script setup lang="ts">
// Главная: асимметричный герой с иллюстрацией щётки, категории,
// новинки и популярное.

import { onMounted, ref } from 'vue'

import BrushIllustration from '@/components/BrushIllustration.vue'
import EmptyState from '@/components/EmptyState.vue'
import ProductCard from '@/components/ProductCard.vue'
import SkeletonCard from '@/components/SkeletonCard.vue'
import { api } from '@/api/client'
import type { BrushVariant, Category, Product } from '@/types'

const loading = ref(true)
const error = ref('')
const categories = ref<Category[]>([])
const newest = ref<Product[]>([])
const popular = ref<Product[]>([])

function variantFor(slug: string): BrushVariant {
  return slug === 'electric' || slug === 'manual' || slug === 'kids' || slug === 'eco'
    ? slug
    : 'manual'
}

async function load(): Promise<void> {
  loading.value = true
  error.value = ''
  try {
    const [cats, fresh, top] = await Promise.all([
      api.categories(),
      api.products({ sort: 'newest', page_size: 4 }),
      api.products({ sort: 'popular', page_size: 4 }),
    ])
    categories.value = cats.categories
    newest.value = fresh.items
    popular.value = top.items
  } catch {
    error.value = 'Каталог сейчас недоступен'
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>

<template>
  <div>
    <!-- Герой -->
    <section class="page grid items-center gap-10 pt-10 pb-14 sm:pt-14 lg:grid-cols-[7fr_5fr]">
      <div>
        <h1 class="text-display max-w-xl">Щётки, которые подходят именно вам</h1>
        <p class="mt-5 max-w-lg text-lg text-muted">
          Электрические, ручные, детские и бамбуковые — десятки моделей в наличии. Фильтры по
          цене, бренду и остатку займут пару минут.
        </p>
        <div class="mt-8 flex flex-wrap gap-3">
          <RouterLink to="/catalog" class="btn btn-primary btn-lg">Смотреть каталог</RouterLink>
          <a href="#categories" class="btn btn-secondary btn-lg">Категории</a>
        </div>
      </div>
      <div class="relative overflow-hidden rounded-card bg-brand-soft px-8 py-6">
        <span class="bristles absolute top-6 right-8 h-3 w-24 text-brand" aria-hidden="true"></span>
        <BrushIllustration
          variant="electric"
          color="#14b8a6"
          animated
          class="mx-auto h-96 w-auto"
        />
      </div>
    </section>

    <EmptyState
      v-if="error"
      title="Не удалось загрузить главную"
      :text="error + '. Проверьте соединение и попробуйте ещё раз.'"
    >
      <button type="button" class="btn btn-primary btn-md mt-2" @click="load">Повторить</button>
    </EmptyState>

    <template v-else>
      <!-- Категории -->
      <section id="categories" class="page scroll-mt-20 pb-14">
        <h2 class="text-h2">Категории</h2>
        <div class="mt-6 grid gap-5 sm:grid-cols-2 lg:grid-cols-4">
          <RouterLink
            v-for="cat in categories"
            :key="cat.slug"
            :to="`/catalog?category=${cat.slug}`"
            class="card group flex flex-col gap-3 p-5 transition-shadow duration-200 hover:shadow-pop"
          >
            <div class="flex h-28 items-end justify-center overflow-hidden rounded-field bg-brand-soft">
              <BrushIllustration
                :variant="variantFor(cat.slug)"
                class="h-24 w-auto transition-transform duration-200 group-hover:-translate-y-0.5"
              />
            </div>
            <span class="font-bold">{{ cat.name }}</span>
            <span class="line-clamp-2 text-sm text-muted">{{ cat.description }}</span>
          </RouterLink>
        </div>
      </section>

      <!-- Новинки -->
      <section class="page pb-14">
        <div class="flex items-baseline justify-between gap-4">
          <h2 class="text-h2">Новинки</h2>
          <RouterLink to="/catalog?sort=newest" class="btn btn-ghost btn-sm">Все товары</RouterLink>
        </div>
        <div class="mt-6 grid gap-5 sm:grid-cols-2 lg:grid-cols-4">
          <template v-if="loading">
            <SkeletonCard v-for="i in 4" :key="i" />
          </template>
          <ProductCard v-for="p in newest" v-else :key="p.slug" :product="p" />
        </div>
      </section>

      <!-- Популярное -->
      <section class="page pb-6">
        <div class="flex items-baseline justify-between gap-4">
          <h2 class="text-h2">Популярное</h2>
          <RouterLink to="/catalog?sort=rating" class="btn btn-ghost btn-sm">Смотреть все</RouterLink>
        </div>
        <div class="mt-6 grid gap-5 sm:grid-cols-2 lg:grid-cols-4">
          <template v-if="loading">
            <SkeletonCard v-for="i in 4" :key="i" />
          </template>
          <ProductCard v-for="p in popular" v-else :key="p.slug" :product="p" />
        </div>
      </section>
    </template>
  </div>
</template>
