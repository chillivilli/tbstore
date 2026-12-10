import { describe, expect, it } from 'vitest'

import { discountPercent, formatDate, formatPrice, formatRating, plural } from '@/utils/format'

describe('formatPrice', () => {
  it('форматирует копейки в рубли со знаком валюты', () => {
    const formatted = formatPrice(1199000)
    expect(formatted).toContain('11')
    expect(formatted).toContain('990')
    expect(formatted).toContain('₽')
  })

  it('округляет до целых рублей', () => {
    expect(formatPrice(17950)).toContain('180')
  })

  it('показывает ноль', () => {
    expect(formatPrice(0)).toContain('0')
  })
})

describe('plural', () => {
  const forms: [string, string, string] = ['щётка', 'щётки', 'щёток']

  it.each([
    [1, '1 щётка'],
    [2, '2 щётки'],
    [4, '4 щётки'],
    [5, '5 щёток'],
    [11, '11 щёток'],
    [12, '12 щёток'],
    [21, '21 щётка'],
    [101, '101 щётка'],
    [111, '111 щёток'],
    [125, '125 щёток'],
  ])('%i → %s', (n, expected) => {
    expect(plural(n, forms)).toBe(expected)
  })
})

describe('formatRating', () => {
  it('заменяет точку на запятую', () => {
    expect(formatRating(4.66)).toBe('4,7')
    expect(formatRating(5)).toBe('5,0')
    expect(formatRating(0)).toBe('0,0')
  })
})

describe('discountPercent', () => {
  it('считает процент скидки', () => {
    expect(discountPercent(599000, 499000)).toBe(17)
    expect(discountPercent(200000, 100000)).toBe(50)
  })

  it('возвращает 0 без скидки или при ошибке данных', () => {
    expect(discountPercent(0, 100)).toBe(0)
    expect(discountPercent(100000, 100000)).toBe(0)
    expect(discountPercent(90000, 100000)).toBe(0)
  })
})

describe('formatDate', () => {
  it('форматирует дату по-русски', () => {
    expect(formatDate('2026-12-10T10:00:00Z')).toContain('2026')
  })

  it('возвращает прочерк для невалидной даты', () => {
    expect(formatDate('не дата')).toBe('—')
  })
})
