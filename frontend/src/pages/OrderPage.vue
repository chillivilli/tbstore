<script setup lang="ts">
// Страница заказа. Email берётся из query, из памяти браузера
// или запрашивается у покупателя.

import { computed, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'

import EmptyState from '@/components/EmptyState.vue'
import { ApiError, api } from '@/api/client'
import { formatDate, formatPrice, plural } from '@/utils/format'
import type { Order } from '@/types'

const props = defineProps<{ number: string }>()
const route = useRoute()

const order = ref<Order | null>(null)
const loading = ref(true)
const notFound = ref(false)
const error = ref('')
const emailInput = ref('')
const emailNeeded = ref(false)

function savedEmail(orderNumber: string): string {
  try {
    const raw = localStorage.getItem('penka.lastOrder')
    if (!raw) return ''
    const parsed: unknown = JSON.parse(raw)
    if (
      typeof parsed === 'object' &&
      parsed !== null &&
      (parsed as { number?: string }).number === orderNumber &&
      typeof (parsed as { email?: string }).email === 'string'
    ) {
      return (parsed as { email: string }).email
    }
  } catch {
    // Повреждённая запись — считаем, что email не сохранён.
  }
  return ''
}

const STATUS_META: Record<Order['status'], { label: string; className: string }> = {
  new: { label: 'Новый', className: 'bg-brand-soft text-brand' },
  confirmed: { label: 'Подтверждён', className: 'bg-amber-soft text-amber' },
  cancelled: { label: 'Отменён', className: 'bg-coral-soft text-coral' },
}

const statusMeta = computed(() =>
  order.value ? STATUS_META[order.value.status] : STATUS_META.new,
)

const paymentLabel = computed(() =>
  order.value?.payment_method === 'cod' ? 'При получении' : 'Картой онлайн',
)

async function load(email: string): Promise<void> {
  loading.value = true
  notFound.value = false
  error.value = ''
  try {
    order.value = await api.order(props.number, email.trim())
    emailNeeded.value = false
  } catch (e) {
    order.value = null
    if (e instanceof ApiError && e.status === 404) {
      notFound.value = true
    } else if (e instanceof ApiError && e.status === 429) {
      error.value = 'Слишком много запросов — подождите секунду'
    } else {
      error.value = 'Не удалось загрузить заказ'
    }
  } finally {
    loading.value = false
  }
}

function submitEmail(): void {
  const email = emailInput.value.trim()
  if (!email) return
  void load(email)
}

function startOver(): void {
  notFound.value = false
  order.value = null
  emailNeeded.value = true
  loading.value = false
}

// Email для поиска: сначала из ссылки, потом из памяти браузера.
function resolveEmail(): string {
  return typeof route.query.email === 'string' ? route.query.email : savedEmail(props.number)
}

function showEmailForm(): void {
  order.value = null
  emailNeeded.value = true
  loading.value = false
}

watch(
  () => props.number,
  () => {
    const email = resolveEmail()
    if (email) {
      emailInput.value = email
      void load(email)
    } else {
      showEmailForm()
    }
  },
)

onMounted(() => {
  const email = resolveEmail()
  if (email) {
    emailInput.value = email
    void load(email)
  } else {
    emailNeeded.value = true
    loading.value = false
  }
})
</script>

<template>
  <div class="page max-w-3xl py-10">
    <h1 class="text-h2">Заказ <span class="font-mono">{{ number }}</span></h1>

    <!-- Форма: нужен email -->
    <EmptyState
      v-if="emailNeeded"
      title="Проверим заказ"
      text="Введите email, на который оформлен заказ, или ссылку из письма."
      class="mt-6"
    >
      <form class="mt-2 flex w-full flex-col gap-3 sm:flex-row" @submit.prevent="submitEmail">
        <input
          v-model="emailInput"
          type="email"
          class="field"
          placeholder="you@example.com"
          aria-label="Email заказа"
          autocomplete="email"
          data-testid="track-email"
        />
        <button type="submit" class="btn btn-primary btn-md shrink-0">Показать заказ</button>
      </form>
    </EmptyState>

    <!-- Загрузка -->
    <div v-else-if="loading" class="mt-6 space-y-4" aria-busy="true">
      <div class="h-24 animate-pulse rounded-card bg-line/60"></div>
      <div class="h-40 animate-pulse rounded-card bg-line/60"></div>
    </div>

    <!-- Не найден / ошибка -->
    <EmptyState
      v-else-if="notFound"
      title="Заказ не найден"
      text="Проверьте номер и email: заказ ищется по паре «номер + email»."
      class="mt-6"
    >
      <button type="button" class="btn btn-primary btn-md mt-2" @click="startOver">
        Ввести другие данные
      </button>
    </EmptyState>

    <EmptyState v-else-if="error" title="Ошибка загрузки" :text="error" class="mt-6">
      <button type="button" class="btn btn-primary btn-md mt-2" @click="load(emailInput)">
        Повторить
      </button>
    </EmptyState>

    <!-- Заказ -->
    <div v-else-if="order" class="mt-6 space-y-6" data-testid="order-details">
      <div class="card flex flex-wrap items-center gap-4 p-5">
        <span
          class="rounded-full px-3 py-1 text-sm font-bold"
          :class="statusMeta.className"
          data-testid="order-status"
        >
          {{ statusMeta.label }}
        </span>
        <span class="text-sm text-muted">от {{ formatDate(order.created_at) }}</span>
        <span class="text-sm text-muted">Оплата: {{ paymentLabel }}</span>
        <RouterLink to="/catalog" class="btn btn-ghost btn-sm ml-auto">Продолжить покупки</RouterLink>
      </div>

      <section class="card p-5" aria-label="Состав заказа">
        <h2 class="font-bold">Состав</h2>
        <ul class="mt-3 space-y-3">
          <li
            v-for="item in order.items"
            :key="item.product_slug"
            class="flex flex-wrap items-baseline justify-between gap-2 text-sm"
          >
            <RouterLink :to="`/products/${item.product_slug}`" class="link">
              {{ item.name }} <span class="text-muted">× {{ item.quantity }}</span>
            </RouterLink>
            <span class="font-medium">{{ formatPrice(item.subtotal_cents) }}</span>
          </li>
        </ul>
        <div class="mt-4 flex justify-between border-t border-line/70 pt-3 text-lg font-extrabold">
          <span>{{ plural(order.items.length, ['позиция', 'позиции', 'позиций']) }}</span>
          <span data-testid="order-total">{{ formatPrice(order.total_cents) }}</span>
        </div>
      </section>

      <section class="card p-5" aria-label="Контакты покупателя">
        <h2 class="font-bold">Покупатель</h2>
        <dl class="mt-3 grid gap-2 text-sm sm:grid-cols-2">
          <div>
            <dt class="text-muted">Имя</dt>
            <dd class="font-medium">{{ order.customer.name }}</dd>
          </div>
          <div>
            <dt class="text-muted">Email</dt>
            <dd class="font-medium">{{ order.customer.email }}</dd>
          </div>
          <div v-if="order.customer.phone">
            <dt class="text-muted">Телефон</dt>
            <dd class="font-medium">{{ order.customer.phone }}</dd>
          </div>
          <div>
            <dt class="text-muted">Адрес</dt>
            <dd class="font-medium">{{ order.customer.address }}</dd>
          </div>
        </dl>
        <p v-if="order.comment" class="mt-3 text-sm">
          <span class="text-muted">Комментарий:</span> {{ order.comment }}
        </p>
      </section>
    </div>
  </div>
</template>
