<script setup lang="ts">
// Звёзды рейтинга: серый контур + закрашенный слой шириной rating/5.

import { computed } from 'vue'

import { formatRating } from '@/utils/format'

const STAR_PATH =
  'M12 2l2.9 6.3 6.9.8-5.1 4.7 1.4 6.8L12 17.3 5.9 20.6l1.4-6.8L2.2 9.1l6.9-.8L12 2z'

const props = withDefaults(
  defineProps<{
    rating: number
    reviews?: number
    // Показывать текст «4,7 · 128 отзывов».
    showValue?: boolean
  }>(),
  { reviews: undefined, showValue: false },
)

const fillWidth = computed(() => `${Math.max(0, Math.min(props.rating, 5)) * 20}%`)

const reviewsLabel = computed(() => {
  if (props.reviews === undefined) return ''
  const n = props.reviews
  const form =
    n % 10 === 1 && n % 100 !== 11
      ? 'отзыв'
      : n % 10 >= 2 && n % 10 <= 4 && (n % 100 < 10 || n % 100 >= 20)
        ? 'отзыва'
        : 'отзывов'
  return `${n} ${form}`
})
</script>

<template>
  <span class="inline-flex items-center gap-1.5">
    <span
      class="relative inline-flex items-center gap-px"
      role="img"
      :aria-label="`Рейтинг ${formatRating(rating)} из 5`"
    >
      <svg
        v-for="i in 5"
        :key="i"
        viewBox="0 0 24 24"
        class="h-4 w-4 shrink-0 text-line"
        aria-hidden="true"
      >
        <path :d="STAR_PATH" fill="currentColor" />
      </svg>
      <span
        class="absolute inset-y-0 left-0 overflow-hidden"
        :style="{ width: fillWidth }"
        aria-hidden="true"
      >
        <span class="inline-flex items-center gap-px">
          <svg v-for="i in 5" :key="i" viewBox="0 0 24 24" class="h-4 w-4 shrink-0 text-star">
            <path :d="STAR_PATH" fill="currentColor" />
          </svg>
        </span>
      </span>
    </span>
    <span v-if="showValue" class="text-sm text-muted">
      <span class="font-semibold text-ink">{{ formatRating(rating) }}</span>
      <template v-if="reviews !== undefined"> · {{ reviewsLabel }}</template>
    </span>
  </span>
</template>
