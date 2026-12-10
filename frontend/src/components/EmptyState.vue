<script setup lang="ts">
// Пустое состояние: объясняет, что произошло, и предлагает действие.

defineProps<{
  title: string
  text?: string
}>()
</script>

<template>
  <div class="card mx-auto flex max-w-md flex-col items-center gap-3 px-6 py-12 text-center">
    <span class="bristles h-4 w-24 text-brand" aria-hidden="true"></span>
    <h2 class="text-xl font-bold">{{ title }}</h2>
    <p v-if="text" class="text-muted">{{ text }}</p>
    <slot />
  </div>
</template>
