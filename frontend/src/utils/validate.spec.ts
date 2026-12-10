import { describe, expect, it } from 'vitest'

import { mapApiField, validateCheckout, type CheckoutForm } from '@/utils/validate'

function validForm(overrides: Partial<CheckoutForm> = {}): CheckoutForm {
  return {
    name: 'Иван Петров',
    email: 'ivan@example.com',
    phone: '+7 900 000-00-00',
    address: 'Москва, Тверская улица, 1',
    comment: '',
    payment_method: 'card',
    ...overrides,
  }
}

describe('validateCheckout', () => {
  it('принимает корректную форму', () => {
    expect(validateCheckout(validForm())).toEqual({})
  })

  it('требует email и проверяет его формат', () => {
    expect(validateCheckout(validForm({ email: '' })).email).toBeTruthy()
    expect(validateCheckout(validForm({ email: 'ivan@example' })).email).toBeTruthy()
    expect(validateCheckout(validForm({ email: 'ivan @example.com' })).email).toBeTruthy()
  })

  it('проверяет длину имени', () => {
    expect(validateCheckout(validForm({ name: 'И' })).name).toBeTruthy()
    expect(validateCheckout(validForm({ name: 'И'.repeat(101) })).name).toBeTruthy()
    expect(validateCheckout(validForm({ name: 'Иван' })).name).toBeUndefined()
  })

  it('телефон необязателен, но проверяется при заполнении', () => {
    expect(validateCheckout(validForm({ phone: '' })).phone).toBeUndefined()
    expect(validateCheckout(validForm({ phone: '123' })).phone).toBeTruthy()
    expect(validateCheckout(validForm({ phone: '+7 (900) 000-00-00' })).phone).toBeUndefined()
    expect(validateCheckout(validForm({ phone: 'звонок' })).phone).toBeTruthy()
  })

  it('проверяет длину адреса', () => {
    expect(validateCheckout(validForm({ address: 'Тв' })).address).toBeTruthy()
    expect(validateCheckout(validForm({ address: 'А'.repeat(301) })).address).toBeTruthy()
    expect(validateCheckout(validForm({ address: 'Тверская' })).address).toBeUndefined()
  })

  it('ограничивает комментарий 500 символами', () => {
    expect(validateCheckout(validForm({ comment: 'А'.repeat(501) })).comment).toBeTruthy()
    expect(validateCheckout(validForm({ comment: 'А'.repeat(500) })).comment).toBeUndefined()
  })

  it('проверяет способ оплаты', () => {
    expect(validateCheckout(validForm({ payment_method: 'bitcoin' })).payment_method).toBeTruthy()
    expect(validateCheckout(validForm({ payment_method: 'cod' })).payment_method).toBeUndefined()
  })
})

describe('mapApiField', () => {
  it('извлекает имя поля из пути API', () => {
    expect(mapApiField('customer.name')).toBe('name')
    expect(mapApiField('items[0].quantity')).toBe('quantity')
    expect(mapApiField('comment')).toBe('comment')
    expect(mapApiField('payment_method')).toBe('payment_method')
  })
})
