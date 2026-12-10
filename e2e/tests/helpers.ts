// Вспомогательные функции для e2e-проверок.

// Цена в UI — «498 ₽» с узким неразрывным пробелом (Intl ru-RU).
// Regex допускает любой пробельный символ перед ₽ и не цепляется
// к «1 498 ₽», требуя не-цифру (или начало строки) перед суммой.
export function priceRe(rubles: number): RegExp {
  return new RegExp(`(^|\\D)${rubles}\\s?₽`, 'u')
}

// Первая цена в тексте карточки/строки: «PureSoft Classic Fresh 249 ₽ …» → 249.
export function firstPrice(text: string): number {
  const match = text.match(/(\d[\d\s ]*)\s?₽/u)
  return match ? Number(match[1].replace(/\D/g, '')) : Number.NaN
}
