<script setup lang="ts">
// Шапка: логотип, навигация, переключатель темы, корзина со счётчиком.

import { useCartStore } from '@/stores/cart'
import { useThemeStore } from '@/stores/theme'

const theme = useThemeStore()
const cart = useCartStore()
</script>

<template>
  <header class="sticky top-0 z-40 border-b border-line/70 bg-porcelain/85 backdrop-blur-md">
    <div class="page flex h-16 items-center gap-3">
      <RouterLink to="/" class="flex items-center gap-2.5" aria-label="Пенка — на главную">
        <span class="flex h-9 w-9 items-center justify-center rounded-full bg-brand">
          <svg viewBox="0 0 24 24" class="h-5 w-5" aria-hidden="true">
            <g transform="rotate(-45 12 12)">
              <rect x="10.5" y="10" width="3" height="10" rx="1.5" fill="#ffffff" />
              <rect x="9" y="4" width="6" height="6" rx="2.5" fill="#ffffff" />
              <g stroke="var(--color-brand)" stroke-width="1.2" stroke-linecap="round">
                <line x1="10.6" y1="5.5" x2="10.6" y2="8.5" />
                <line x1="12" y1="5.5" x2="12" y2="8.5" />
                <line x1="13.4" y1="5.5" x2="13.4" y2="8.5" />
              </g>
            </g>
          </svg>
        </span>
        <span class="text-lg font-extrabold tracking-tight">Пенка</span>
      </RouterLink>

      <nav class="ml-3 flex items-center gap-1" aria-label="Основная навигация">
        <RouterLink
          to="/catalog"
          class="btn btn-ghost btn-sm"
          active-class="bg-brand-soft text-ink"
        >
          Каталог
        </RouterLink>
        <RouterLink
          to="/track"
          class="btn btn-ghost btn-sm hidden sm:inline-flex"
          active-class="bg-brand-soft text-ink"
        >
          Мой заказ
        </RouterLink>
      </nav>

      <div class="ml-auto flex items-center gap-1.5">
        <button
          type="button"
          class="btn btn-ghost h-9 w-9 p-0"
          :aria-label="theme.theme === 'dark' ? 'Включить светлую тему' : 'Включить тёмную тему'"
          data-testid="theme-toggle"
          @click="theme.toggle"
        >
          <svg v-if="theme.theme === 'dark'" viewBox="0 0 24 24" class="h-5 w-5" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" aria-hidden="true">
            <circle cx="12" cy="12" r="4.2" />
            <path d="M12 2.8v2.4M12 18.8v2.4M2.8 12h2.4M18.8 12h2.4M5.5 5.5l1.7 1.7M16.8 16.8l1.7 1.7M18.5 5.5l-1.7 1.7M7.2 16.8l-1.7 1.7" />
          </svg>
          <svg v-else viewBox="0 0 24 24" class="h-5 w-5" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
            <path d="M20.5 14.6A8.5 8.5 0 0 1 9.4 3.5a8.5 8.5 0 1 0 11.1 11.1z" />
          </svg>
        </button>

        <RouterLink
          to="/cart"
          class="btn btn-ghost relative h-9 gap-1.5 px-3"
          aria-label="Корзина"
        >
          <svg viewBox="0 0 24 24" class="h-5 w-5" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
            <path d="M6.5 7.5h11l1.2 12.2a1 1 0 0 1-1 1.1H6.3a1 1 0 0 1-1-1.1L6.5 7.5z" />
            <path d="M9.2 9.5V6.8a2.8 2.8 0 0 1 5.6 0v2.7" />
          </svg>
          <span class="hidden text-sm font-semibold sm:inline">Корзина</span>
          <span
            v-if="cart.count > 0"
            class="flex h-5 min-w-5 items-center justify-center rounded-full bg-brand px-1 text-xs font-bold text-on-brand"
            data-testid="cart-count"
          >
            {{ cart.count }}
          </span>
        </RouterLink>
      </div>
    </div>
  </header>
</template>
