<script setup lang="ts">
// Поиск заказа: номер + email → страница заказа.

import { ref } from 'vue'
import { useRouter } from 'vue-router'

const router = useRouter()

const number = ref('')
const email = ref('')
const error = ref('')

function submit(): void {
  const trimmedNumber = number.value.trim()
  const trimmedEmail = email.value.trim()
  if (!trimmedNumber || !trimmedEmail) {
    error.value = 'Заполните номер заказа и email'
    return
  }
  error.value = ''
  void router.push({
    name: 'order',
    params: { number: trimmedNumber },
    query: { email: trimmedEmail },
  })
}
</script>

<template>
  <div class="page flex justify-center py-16">
    <div class="card w-full max-w-md space-y-5 p-6">
      <div>
        <h1 class="text-h2">Найти заказ</h1>
        <p class="mt-2 text-sm text-muted">
          Введите номер заказа и email, на который он оформлен. Номер приходит в письме
          после оформления.
        </p>
      </div>

      <form class="space-y-4" @submit.prevent="submit">
        <div>
          <label class="field-label" for="track-number">Номер заказа</label>
          <input
            id="track-number"
            v-model="number"
            type="text"
            class="field font-mono"
            placeholder="TB-261210-ABCDEF"
            autocomplete="off"
            data-testid="track-number"
          />
        </div>
        <div>
          <label class="field-label" for="track-email-input">Email</label>
          <input
            id="track-email-input"
            v-model="email"
            type="email"
            class="field"
            placeholder="you@example.com"
            autocomplete="email"
            data-testid="track-email"
          />
        </div>
        <p v-if="error" class="text-sm text-coral" role="alert">{{ error }}</p>
        <button type="submit" class="btn btn-primary btn-lg w-full" data-testid="track-submit">
          Найти заказ
        </button>
      </form>
    </div>
  </div>
</template>
