// Форматирование цен, дат и числительных для русскоязычного UI.

const ruble = new Intl.NumberFormat('ru-RU', {
  style: 'currency',
  currency: 'RUB',
  maximumFractionDigits: 0,
})

// Форматирует цену из копеек в рубли: 1199000 → «11 990 ₽».
export function formatPrice(cents: number): string {
  return ruble.format(cents / 100)
}

// Форматирует дату заказа: «10 декабря 2026».
export function formatDate(iso: string): string {
  const date = new Date(iso)
  if (Number.isNaN(date.getTime())) return '—'
  return new Intl.DateTimeFormat('ru-RU', {
    day: 'numeric',
    month: 'long',
    year: 'numeric',
  }).format(date)
}

const pluralForms = [
  (n: number) => n % 10 === 1 && n % 100 !== 11,
  (n: number) => n % 10 >= 2 && n % 10 <= 4 && (n % 100 < 10 || n % 100 >= 20),
  () => true,
]

// Русское склонение: plural(5, ['щётка', 'щётки', 'щёток']) → «щёток».
export function plural(n: number, forms: [string, string, string]): string {
  const idx = pluralForms.findIndex((f) => f(n))
  return `${n} ${forms[idx] ?? forms[2]}`
}

// «4,7» — рейтинг с запятой как разделителем.
export function formatRating(rating: number): string {
  return rating.toFixed(1).replace('.', ',')
}

// Процент скидки по старой и новой цене (0, если цены нет).
export function discountPercent(oldPriceCents: number, priceCents: number): number {
  if (oldPriceCents <= priceCents) return 0
  return Math.round((1 - priceCents / oldPriceCents) * 100)
}

// Склонение в строке товара: pluralLines(2, 'товар') → «2 товара».
export function pluralLines(n: number, singular: string, few: string, many: string): string {
  return plural(n, [singular, few, many])
}
