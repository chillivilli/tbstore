<script setup lang="ts">
// Чекаут: контакты и способ оплаты. Валидация зеркалит бэкенд,
// ошибки API возвращаются на конкретные поля.

import { computed, onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'

import EmptyState from '@/components/EmptyState.vue'
import { ApiError, api } from '@/api/client'
import { useCartStore } from '@/stores/cart'
import { formatPrice } from '@/utils/format'
import { mapApiField, validateCheckout, type CheckoutErrors, type CheckoutForm } from '@/utils/validate'

const router = useRouter()
const cart = useCartStore()

const form = reactive<CheckoutForm>({
  name: '',
  email: '',
  phone: '',
  address: '',
  comment: '',
  payment_method: 'card',
})

const errors = ref<CheckoutErrors>({})
const apiError = ref('')
const submitting = ref(false)
const formRef = ref<HTMLFormElement | null>(null)

const FIELD_KEYS = ['name', 'email', 'phone', 'address', 'comment', 'payment_method'] as const

const canSubmit = computed(() => !cart.isEmpty && !submitting.value)

onMounted(() => {
  if (cart.isEmpty) void router.replace({ name: 'cart' })
})

function fieldError(key: keyof CheckoutForm): string {
  return errors.value[key] ?? ''
}

function clearFieldError(key: keyof CheckoutForm): void {
  const next = { ...errors.value }
  delete next[key]
  errors.value = next
}

async function submit(): Promise<void> {
  errors.value = validateCheckout(form)
  apiError.value = ''
  if (Object.keys(errors.value).length > 0) {
    // Фокус на первое поле с ошибкой.
    formRef.value
      ?.querySelector<HTMLElement>('[aria-invalid="true"]')
      ?.focus()
    return
  }

  submitting.value = true
  try {
    const order = await api.createOrder({
      customer: {
        name: form.name.trim(),
        email: form.email.trim(),
        phone: form.phone.trim(),
        address: form.address.trim(),
      },
      comment: form.comment.trim(),
      payment_method: form.payment_method,
      items: cart.lines.map((l) => ({ product_slug: l.slug, quantity: l.quantity })),
    })

    try {
      localStorage.setItem(
        'penka.lastOrder',
        JSON.stringify({ number: order.number, email: form.email.trim() }),
      )
    } catch {
      // Не удалось запомнить — страница заказа запросит email вручную.
    }
    cart.clear()
    void router.replace({
      name: 'order',
      params: { number: order.number },
      query: { email: form.email.trim() },
    })
  } catch (e) {
    if (e instanceof ApiError) {
      if (e.code === 'validation_error') {
        const fieldErrors: CheckoutErrors = {}
        const messages: string[] = []
        for (const f of e.fields) {
          const key = mapApiField(f.field)
          if ((FIELD_KEYS as readonly string[]).includes(key)) {
            fieldErrors[key as keyof CheckoutForm] = f.message
          } else {
            messages.push(f.message)
          }
        }
        errors.value = fieldErrors
        if (messages.length) apiError.value = messages.join('; ')
      } else if (e.code === 'out_of_stock') {
        apiError.value =
          'Часть товаров закончилась, пока корзина ждала. Обновите количество в корзине.'
      } else if (e.code === 'rate_limited') {
        apiError.value = 'Слишком много запросов. Подождите минуту и попробуйте снова.'
      } else {
        apiError.value = 'Не удалось оформить заказ. Попробуйте ещё раз.'
      }
    } else {
      apiError.value = 'Сервер недоступен. Попробуйте позже.'
    }
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <div class="page py-10">
    <h1 class="text-h2">Оформление заказа</h1>

    <EmptyState
      v-if="cart.isEmpty"
      title="Корзина пуста"
      text="Добавьте товары, чтобы оформить заказ."
      class="mt-8"
    >
      <RouterLink to="/catalog" class="btn btn-primary btn-md mt-2">В каталог</RouterLink>
    </EmptyState>

    <form
      v-else
      ref="formRef"
      class="mt-6 grid gap-8 lg:grid-cols-[1fr_360px]"
      novalidate
      data-testid="checkout-form"
      @submit.prevent="submit"
    >
      <div class="card space-y-5 p-5">
        <p v-if="apiError" class="rounded-field bg-coral-soft px-4 py-3 text-sm text-coral" role="alert" data-testid="api-error">
          {{ apiError }}
        </p>

        <div>
          <label class="field-label" for="co-name">Имя и фамилия</label>
          <input
            id="co-name"
            v-model="form.name"
            type="text"
            class="field"
            :class="{ 'field-invalid': fieldError('name') }"
            :aria-invalid="Boolean(fieldError('name'))"
            aria-describedby="co-name-error"
            autocomplete="name"
            data-testid="field-name"
            @input="clearFieldError('name')"
          />
          <p v-if="fieldError('name')" id="co-name-error" class="field-error">{{ fieldError('name') }}</p>
        </div>

        <div class="grid gap-5 sm:grid-cols-2">
          <div>
            <label class="field-label" for="co-email">Email</label>
            <input
              id="co-email"
              v-model="form.email"
              type="email"
              class="field"
              :class="{ 'field-invalid': fieldError('email') }"
              :aria-invalid="Boolean(fieldError('email'))"
              aria-describedby="co-email-error"
              autocomplete="email"
              placeholder="you@example.com"
              data-testid="field-email"
              @input="clearFieldError('email')"
            />
            <p v-if="fieldError('email')" id="co-email-error" class="field-error">{{ fieldError('email') }}</p>
          </div>
          <div>
            <label class="field-label" for="co-phone">Телефон <span class="text-muted">(необязательно)</span></label>
            <input
              id="co-phone"
              v-model="form.phone"
              type="tel"
              class="field"
              :class="{ 'field-invalid': fieldError('phone') }"
              :aria-invalid="Boolean(fieldError('phone'))"
              aria-describedby="co-phone-error"
              autocomplete="tel"
              placeholder="+7 900 000-00-00"
              data-testid="field-phone"
              @input="clearFieldError('phone')"
            />
            <p v-if="fieldError('phone')" id="co-phone-error" class="field-error">{{ fieldError('phone') }}</p>
          </div>
        </div>

        <div>
          <label class="field-label" for="co-address">Адрес доставки</label>
          <input
            id="co-address"
            v-model="form.address"
            type="text"
            class="field"
            :class="{ 'field-invalid': fieldError('address') }"
            :aria-invalid="Boolean(fieldError('address'))"
            aria-describedby="co-address-error"
            autocomplete="street-address"
            placeholder="Город, улица, дом, квартира"
            data-testid="field-address"
            @input="clearFieldError('address')"
          />
          <p v-if="fieldError('address')" id="co-address-error" class="field-error">{{ fieldError('address') }}</p>
        </div>

        <div>
          <label class="field-label" for="co-comment">Комментарий <span class="text-muted">(необязательно)</span></label>
          <textarea
            id="co-comment"
            v-model="form.comment"
            rows="3"
            class="field resize-none"
            :class="{ 'field-invalid': fieldError('comment') }"
            :aria-invalid="Boolean(fieldError('comment'))"
            aria-describedby="co-comment-error"
            placeholder="Пожелания к доставке"
            data-testid="field-comment"
            @input="clearFieldError('comment')"
          />
          <p v-if="fieldError('comment')" id="co-comment-error" class="field-error">{{ fieldError('comment') }}</p>
        </div>

        <fieldset>
          <legend class="field-label">Способ оплаты</legend>
          <div class="grid gap-3 sm:grid-cols-2">
            <label
              class="flex cursor-pointer items-center gap-3 rounded-field border px-4 py-3 text-sm font-medium transition-colors"
              :class="form.payment_method === 'card' ? 'border-brand bg-brand-soft' : 'border-line hover:border-brand'"
            >
              <input v-model="form.payment_method" type="radio" name="payment" value="card" class="h-4 w-4 accent-[var(--color-brand)]" data-testid="payment-card" />
              Картой онлайн
            </label>
            <label
              class="flex cursor-pointer items-center gap-3 rounded-field border px-4 py-3 text-sm font-medium transition-colors"
              :class="form.payment_method === 'cod' ? 'border-brand bg-brand-soft' : 'border-line hover:border-brand'"
            >
              <input v-model="form.payment_method" type="radio" name="payment" value="cod" class="h-4 w-4 accent-[var(--color-brand)]" data-testid="payment-cod" />
              При получении
            </label>
          </div>
        </fieldset>
      </div>

      <aside class="card h-fit space-y-4 p-5 lg:sticky lg:top-24" aria-label="Ваш заказ">
        <h2 class="font-bold">Ваш заказ</h2>
        <ul class="space-y-2 text-sm">
          <li v-for="line in cart.lines" :key="line.slug" class="flex justify-between gap-3">
            <span class="text-muted">
              {{ line.name }} × {{ line.quantity }}
            </span>
            <span class="shrink-0 font-medium">{{ formatPrice(line.price_cents * line.quantity) }}</span>
          </li>
        </ul>
        <div class="flex justify-between border-t border-line/70 pt-3 text-lg font-extrabold" data-testid="checkout-total">
          <span>Итого</span>
          <span>{{ formatPrice(cart.totalCents) }}</span>
        </div>
        <button
          type="submit"
          class="btn btn-primary btn-lg w-full"
          :disabled="!canSubmit"
          data-testid="submit-order"
        >
          {{ submitting ? 'Отправляем…' : 'Подтвердить заказ' }}
        </button>
        <RouterLink to="/cart" class="btn btn-ghost btn-sm w-full">Вернуться в корзину</RouterLink>
      </aside>
    </form>
  </div>
</template>
