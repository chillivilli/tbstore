// Клиентская валидация формы чекаута.
// Зеркалит правила бэкенда (backend/internal/service/orders.go),
// чтобы ошибка появлялась сразу, а не после round-trip'а.

export interface CheckoutForm {
  name: string
  email: string
  phone: string
  address: string
  comment: string
  payment_method: string
}

export type CheckoutErrors = Partial<Record<keyof CheckoutForm, string>>

const EMAIL_RE = /^[^@\s]+@[^@\s]+\.[^@\s]+$/
const PHONE_RE = /^[0-9()+\-\s]+$/

const runes = (s: string): number => Array.from(s.trim()).length

export function validateCheckout(form: CheckoutForm): CheckoutErrors {
  const errors: CheckoutErrors = {}

  const name = runes(form.name)
  if (name < 2 || name > 100) errors.name = 'Имя должно быть от 2 до 100 символов'

  if (!form.email.trim()) errors.email = 'Укажите email'
  else if (!EMAIL_RE.test(form.email.trim())) errors.email = 'Похоже на опечатку: проверьте email'

  if (form.phone.trim()) {
    const phone = form.phone.trim()
    if (phone.length < 5 || phone.length > 30 || !PHONE_RE.test(phone)) {
      errors.phone = 'Телефон: только цифры, скобки, + и дефис'
    }
  }

  const address = runes(form.address)
  if (address < 5 || address > 300) errors.address = 'Адрес должен быть от 5 до 300 символов'

  if (runes(form.comment) > 500) errors.comment = 'Комментарий не длиннее 500 символов'

  if (!['card', 'cod'].includes(form.payment_method)) {
    errors.payment_method = 'Выберите способ оплаты'
  }

  return errors
}

// Позиция ошибки по имени поля API: "items[0].quantity" → ключ формы.
export function mapApiField(field: string): string {
  const dot = field.lastIndexOf('.')
  return dot >= 0 ? field.slice(dot + 1) : field
}
