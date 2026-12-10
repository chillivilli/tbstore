<script setup lang="ts">
// Подвал: категории, разделы для покупателя, контакты.

const categories = [
  { slug: 'electric', name: 'Электрические щётки' },
  { slug: 'manual', name: 'Ручные щётки' },
  { slug: 'kids', name: 'Детские щётки' },
  { slug: 'eco', name: 'Эко и бамбук' },
] as const
</script>

<template>
  <footer class="mt-16 border-t border-line bg-surface/60">
    <div class="page grid gap-8 py-10 sm:grid-cols-2 lg:grid-cols-4">
      <div>
        <p class="text-lg font-extrabold tracking-tight">Пенка</p>
        <span class="bristles mt-3 block h-3 w-20 text-brand" aria-hidden="true"></span>
        <p class="mt-3 text-sm text-muted">
          Интернет-магазин зубных щёток. Помогаем подобрать щётку под прикус, режим и возраст —
          от малышей до всей семьи.
        </p>
      </div>

      <nav aria-label="Категории каталога">
        <h2 class="text-sm font-bold">Каталог</h2>
        <ul class="mt-3 space-y-2 text-sm">
          <li v-for="c in categories" :key="c.slug">
            <RouterLink :to="`/catalog?category=${c.slug}`" class="link">{{ c.name }}</RouterLink>
          </li>
        </ul>
      </nav>

      <nav aria-label="Покупателю">
        <h2 class="text-sm font-bold">Покупателю</h2>
        <ul class="mt-3 space-y-2 text-sm">
          <li><RouterLink to="/catalog" class="link">Все товары</RouterLink></li>
          <li><RouterLink to="/cart" class="link">Корзина</RouterLink></li>
          <li><RouterLink to="/track" class="link">Найти мой заказ</RouterLink></li>
        </ul>
      </nav>

      <div>
        <h2 class="text-sm font-bold">Поддержка</h2>
        <p class="mt-3 text-sm text-muted">
          help@penka.example<br />
          Ежедневно с 9:00 до 21:00 МСК
        </p>
      </div>
    </div>

    <div class="border-t border-line/70">
      <div
        class="page flex flex-col gap-1 py-4 text-xs text-muted sm:flex-row sm:items-center sm:justify-between"
      >
        <span>© 2026 Пенка</span>
        <span>Учебный проект: Go, Vue 3 и PostgreSQL под Kubernetes</span>
      </div>
    </div>
  </footer>
</template>
