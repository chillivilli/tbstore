<script setup lang="ts">
// Счётчик количества: − число +, с клампом по остатку.

import { computed } from 'vue'

const props = withDefaults(
  defineProps<{
    modelValue: number
    max?: number
    min?: number
    // Компактный размер для карточек товара.
    small?: boolean
  }>(),
  { max: 20, min: 1, small: false },
)

const emit = defineEmits<{ 'update:modelValue': [value: number] }>()

const canDecrease = computed(() => props.modelValue > props.min)
const canIncrease = computed(() => props.modelValue < props.max)

function decrease(): void {
  if (canDecrease.value) emit('update:modelValue', props.modelValue - 1)
}

function increase(): void {
  if (canIncrease.value) emit('update:modelValue', props.modelValue + 1)
}

function onInput(event: Event): void {
  const target = event.target as HTMLInputElement
  const parsed = Number.parseInt(target.value, 10)
  if (Number.isNaN(parsed)) return
  emit('update:modelValue', Math.min(Math.max(parsed, props.min), props.max))
}
</script>

<template>
  <span
    class="inline-flex items-center rounded-full border border-line bg-surface"
    :class="small ? 'h-8' : 'h-10'"
  >
    <button
      type="button"
      class="btn-ghost inline-flex items-center justify-center rounded-full font-semibold disabled:opacity-40"
      :class="small ? 'h-8 w-8 text-base' : 'h-10 w-10 text-lg'"
      :disabled="!canDecrease"
      aria-label="Уменьшить количество"
      @click="decrease"
    >
      −
    </button>
    <input
      :value="modelValue"
      type="text"
      inputmode="numeric"
      class="w-8 border-none bg-transparent text-center font-semibold focus:outline-none"
      :class="small ? 'text-sm' : 'text-base'"
      aria-label="Количество"
      @change="onInput"
    />
    <button
      type="button"
      class="btn-ghost inline-flex items-center justify-center rounded-full font-semibold disabled:opacity-40"
      :class="small ? 'h-8 w-8 text-base' : 'h-10 w-10 text-lg'"
      :disabled="!canIncrease"
      aria-label="Увеличить количество"
      @click="increase"
    >
      +
    </button>
  </span>
</template>
