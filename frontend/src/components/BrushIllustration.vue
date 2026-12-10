<script setup lang="ts">
// Параметрическая SVG-иллюстрация зубной щётки вместо фотографий:
// вариант берётся из категории товара, цвет — из product.color.

import type { BrushVariant } from '@/types'

withDefaults(
  defineProps<{
    variant?: BrushVariant
    color?: string
    // Анимация «прорастания» щетины — для героя, один раз при загрузке.
    animated?: boolean
  }>(),
  { variant: 'manual', color: '#107A6E', animated: false },
)
</script>

<template>
  <svg
    viewBox="0 0 120 320"
    fill="none"
    xmlns="http://www.w3.org/2000/svg"
    :class="animated ? 'brush-animated' : ''"
    aria-hidden="true"
    focusable="false"
  >
    <!-- Электрическая -->
    <g v-if="variant === 'electric'">
      <rect x="36" y="14" width="48" height="52" rx="26" fill="var(--color-surface)" stroke="var(--color-line)" stroke-width="1.5" />
      <g>
        <line class="bristle-line" x1="46" y1="24" x2="46" y2="56" stroke="var(--color-brand)" stroke-width="3.5" stroke-linecap="round" />
        <line class="bristle-line" x1="53" y1="24" x2="53" y2="56" stroke="var(--color-brand)" stroke-width="3.5" stroke-linecap="round" />
        <line class="bristle-line" x1="60" y1="24" x2="60" y2="56" stroke="var(--color-brand)" stroke-width="3.5" stroke-linecap="round" />
        <line class="bristle-line" x1="67" y1="24" x2="67" y2="56" stroke="var(--color-brand)" stroke-width="3.5" stroke-linecap="round" />
        <line class="bristle-line" x1="74" y1="24" x2="74" y2="56" stroke="var(--color-brand)" stroke-width="3.5" stroke-linecap="round" />
      </g>
      <rect x="52" y="64" width="16" height="26" rx="8" :fill="color" />
      <rect x="38" y="86" width="44" height="212" rx="22" :fill="color" />
      <circle cx="60" cy="148" r="11" fill="#ffffff" opacity="0.92" />
      <circle cx="60" cy="149" r="5" stroke="var(--color-brand)" stroke-width="2.5" />
      <line x1="60" y1="141" x2="60" y2="146" stroke="var(--color-brand)" stroke-width="2.5" stroke-linecap="round" />
      <circle cx="49" cy="196" r="3" fill="#ffffff" opacity="0.5" />
      <circle cx="60" cy="196" r="3" fill="#ffffff" opacity="0.5" />
      <circle cx="71" cy="196" r="3" fill="#ffffff" opacity="0.5" />
    </g>

    <!-- Ручная -->
    <g v-else-if="variant === 'manual'">
      <rect x="44" y="18" width="32" height="48" rx="16" fill="var(--color-surface)" stroke="var(--color-line)" stroke-width="1.5" />
      <g>
        <line class="bristle-line" x1="52" y1="27" x2="52" y2="57" stroke="var(--color-brand)" stroke-width="3.5" stroke-linecap="round" />
        <line class="bristle-line" x1="57" y1="27" x2="57" y2="57" stroke="var(--color-brand)" stroke-width="3.5" stroke-linecap="round" />
        <line class="bristle-line" x1="63" y1="27" x2="63" y2="57" stroke="var(--color-brand)" stroke-width="3.5" stroke-linecap="round" />
        <line class="bristle-line" x1="68" y1="27" x2="68" y2="57" stroke="var(--color-brand)" stroke-width="3.5" stroke-linecap="round" />
      </g>
      <rect x="55" y="62" width="10" height="28" rx="5" :fill="color" />
      <rect x="46" y="86" width="28" height="206" rx="14" :fill="color" />
      <rect x="52" y="100" width="4" height="140" rx="2" fill="#ffffff" opacity="0.28" />
    </g>

    <!-- Детская -->
    <g v-else-if="variant === 'kids'">
      <rect x="28" y="16" width="64" height="56" rx="28" fill="var(--color-surface)" stroke="var(--color-line)" stroke-width="1.5" />
      <g>
        <line class="bristle-line" x1="38" y1="26" x2="38" y2="62" stroke="var(--color-brand)" stroke-width="4" stroke-linecap="round" />
        <line class="bristle-line" x1="45" y1="26" x2="45" y2="62" stroke="var(--color-brand)" stroke-width="4" stroke-linecap="round" />
        <line class="bristle-line" x1="53" y1="26" x2="53" y2="62" stroke="var(--color-brand)" stroke-width="4" stroke-linecap="round" />
        <line class="bristle-line" x1="60" y1="26" x2="60" y2="62" stroke="var(--color-brand)" stroke-width="4" stroke-linecap="round" />
        <line class="bristle-line" x1="67" y1="26" x2="67" y2="62" stroke="var(--color-brand)" stroke-width="4" stroke-linecap="round" />
        <line class="bristle-line" x1="75" y1="26" x2="75" y2="62" stroke="var(--color-brand)" stroke-width="4" stroke-linecap="round" />
        <line class="bristle-line" x1="82" y1="26" x2="82" y2="62" stroke="var(--color-brand)" stroke-width="4" stroke-linecap="round" />
      </g>
      <rect x="48" y="70" width="24" height="22" rx="11" :fill="color" />
      <rect x="36" y="88" width="48" height="184" rx="24" :fill="color" />
      <circle cx="60" cy="148" r="9" fill="#ffffff" opacity="0.85" />
      <circle cx="60" cy="178" r="4.5" fill="#ffffff" opacity="0.45" />
      <circle cx="60" cy="198" r="4.5" fill="#ffffff" opacity="0.45" />
    </g>

    <!-- Эко / бамбук -->
    <g v-else>
      <rect x="42" y="20" width="36" height="46" rx="18" fill="var(--color-surface)" stroke="var(--color-line)" stroke-width="1.5" />
      <g>
        <line class="bristle-line" x1="51" y1="28" x2="51" y2="58" stroke="#d8c3a5" stroke-width="3.5" stroke-linecap="round" />
        <line class="bristle-line" x1="57" y1="28" x2="57" y2="58" stroke="#d8c3a5" stroke-width="3.5" stroke-linecap="round" />
        <line class="bristle-line" x1="63" y1="28" x2="63" y2="58" stroke="#d8c3a5" stroke-width="3.5" stroke-linecap="round" />
        <line class="bristle-line" x1="69" y1="28" x2="69" y2="58" stroke="#d8c3a5" stroke-width="3.5" stroke-linecap="round" />
      </g>
      <rect x="54" y="62" width="12" height="26" rx="6" fill="#e7d8bc" />
      <rect x="45" y="84" width="30" height="208" rx="15" fill="#e7d8bc" />
      <line x1="53" y1="100" x2="53" y2="262" stroke="#c9b38e" stroke-width="2" stroke-linecap="round" />
      <line x1="67" y1="120" x2="67" y2="240" stroke="#c9b38e" stroke-width="2" stroke-linecap="round" />
      <rect x="45" y="150" width="30" height="54" rx="14" :fill="color" />
    </g>
  </svg>
</template>

<style scoped>
.brush-animated .bristle-line {
  transform-box: fill-box;
  transform-origin: top center;
  animation: bristle-in 0.45s ease backwards;
}
.brush-animated .bristle-line:nth-of-type(2) {
  animation-delay: 0.07s;
}
.brush-animated .bristle-line:nth-of-type(3) {
  animation-delay: 0.14s;
}
.brush-animated .bristle-line:nth-of-type(4) {
  animation-delay: 0.21s;
}
.brush-animated .bristle-line:nth-of-type(5) {
  animation-delay: 0.28s;
}
.brush-animated .bristle-line:nth-of-type(6) {
  animation-delay: 0.35s;
}
.brush-animated .bristle-line:nth-of-type(7) {
  animation-delay: 0.42s;
}

@keyframes bristle-in {
  from {
    transform: scaleY(0);
    opacity: 0;
  }
}
</style>
