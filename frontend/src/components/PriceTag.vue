<script setup lang="ts">
// Цена с зачёркнутой старой и коралловым бейджем скидки.

import { computed } from 'vue'

import { discountPercent, formatPrice } from '@/utils/format'

const props = defineProps<{
  priceCents: number
  oldPriceCents?: number | null
}>()

const discount = computed(() =>
  props.oldPriceCents ? discountPercent(props.oldPriceCents, props.priceCents) : 0,
)
</script>

<template>
  <span class="inline-flex flex-wrap items-baseline gap-x-2 gap-y-1">
    <span class="text-lg font-bold tracking-tight">{{ formatPrice(priceCents) }}</span>
    <template v-if="oldPriceCents && discount > 0">
      <span class="text-sm text-muted line-through">{{ formatPrice(oldPriceCents) }}</span>
      <span
        class="rounded-full bg-coral-soft px-2 py-0.5 text-xs font-bold text-coral"
        data-testid="discount-badge"
      >
        −{{ discount }}%
      </span>
    </template>
  </span>
</template>
