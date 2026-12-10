<script setup lang="ts">
// Постраничная навигация с «окном» страниц и ellipsis.

import { computed } from 'vue'

const props = defineProps<{
  page: number
  totalPages: number
}>()

const emit = defineEmits<{ change: [page: number] }>()

// Показываем до 7 номеров: 1 … 3 4 5 … 12.
const pages = computed<(number | 'gap')[]>(() => {
  const total = props.totalPages
  const current = props.page
  if (total <= 7) return Array.from({ length: total }, (_, i) => i + 1)

  const window = new Set<number>([1, total, current])
  if (current <= 3) [2, 3, 4].forEach((p) => window.add(p))
  else if (current >= total - 2) [total - 3, total - 2, total - 1].forEach((p) => window.add(p))
  else [current - 1, current, current + 1].forEach((p) => window.add(p))

  const sorted = Array.from(window)
    .filter((p) => p >= 1 && p <= total)
    .sort((a, b) => a - b)

  const withGaps: (number | 'gap')[] = []
  let prev = 0
  for (const p of sorted) {
    if (prev && p - prev > 1) withGaps.push('gap')
    withGaps.push(p)
    prev = p
  }
  return withGaps
})

function go(page: number): void {
  if (page >= 1 && page <= props.totalPages && page !== props.page) {
    emit('change', page)
  }
}
</script>

<template>
  <nav
    v-if="totalPages > 1"
    class="flex items-center justify-center gap-1"
    aria-label="Страницы каталога"
  >
    <button
      type="button"
      class="btn btn-secondary h-9 w-9 p-0 text-sm"
      :disabled="page <= 1"
      aria-label="Предыдущая страница"
      @click="go(page - 1)"
    >
      ‹
    </button>
    <template v-for="(item, index) in pages" :key="index">
      <span v-if="item === 'gap'" class="px-1 text-muted">…</span>
      <button
        v-else
        type="button"
        class="btn h-9 w-9 p-0 text-sm"
        :class="item === page ? 'btn-primary' : 'btn-secondary'"
        :aria-current="item === page ? 'page' : undefined"
        @click="go(item)"
      >
        {{ item }}
      </button>
    </template>
    <button
      type="button"
      class="btn btn-secondary h-9 w-9 p-0 text-sm"
      :disabled="page >= totalPages"
      aria-label="Следующая страница"
      @click="go(page + 1)"
    >
      ›
    </button>
  </nav>
</template>
