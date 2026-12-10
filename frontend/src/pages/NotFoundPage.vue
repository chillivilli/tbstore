<script setup lang="ts">
// 404: страница не найдена.
</script>

<template>
  <div class="page flex flex-col items-center py-24 text-center">
    <span class="bristles h-4 w-28 text-brand" aria-hidden="true"></span>
    <p class="text-display mt-4 text-brand">404</p>
    <h1 class="mt-2 text-2xl font-bold">Такой страницы нет</h1>
    <p class="mt-2 max-w-sm text-muted">
      Возможно, ссылка устарела или товар распродан. Загляните в каталог — щётки на месте.
    </p>
    <div class="mt-6 flex flex-wrap justify-center gap-3">
      <RouterLink to="/" class="btn btn-primary btn-md">На главную</RouterLink>
      <RouterLink to="/catalog" class="btn btn-secondary btn-md">В каталог</RouterLink>
    </div>
  </div>
</template>
