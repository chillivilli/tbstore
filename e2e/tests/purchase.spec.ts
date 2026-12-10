import { expect, test } from '@playwright/test'

import { priceRe } from './helpers'

// Товары с большим остатком — покупка безопасна для многократных прогонов.
const IN_STOCK_SLUG = 'puresoft-classic-fresh' // 200 шт., 249 ₽
const IN_STOCK_SLUG_2 = 'puresoft-ultrathin' // 150 шт.
const SOLD_OUT_SLUG = 'freshline-compact-travel' // 0 шт.

test.describe('Покупка', () => {
  test('полный цикл: товар → корзина → оформление → заказ', async ({ page }) => {
    await page.goto(`/products/${IN_STOCK_SLUG}`)
    await expect(page.getByTestId('product-page')).toBeVisible()
    await expect(page.getByTestId('stock-note')).toHaveText('В наличии')

    // Увеличиваем количество до 2. exact: true — иначе подстрока «количество»
    // захватывает кнопки «Уменьшить/Увеличить количество».
    await page.getByRole('button', { name: 'Увеличить количество' }).click()
    await expect(page.getByLabel('Количество', { exact: true })).toHaveValue('2')

    await page.getByTestId('add-to-cart').click()
    await expect(page.getByTestId('cart-count')).toHaveText('2')

    await page.goto('/cart')
    await expect(page.getByTestId('cart-line')).toHaveCount(1)
    await expect(page.getByTestId('line-total')).toContainText(priceRe(498))
    await expect(page.getByTestId('cart-total')).toContainText(priceRe(498))

    await page.getByTestId('go-checkout').click()
    await expect(page).toHaveURL(/\/checkout$/)
    await expect(page.getByTestId('checkout-total')).toContainText(priceRe(498))

    // Пустая форма: клиентская валидация повторяет правила API.
    await page.getByTestId('submit-order').click()
    await expect(page.getByText('Имя должно быть от 2 до 100 символов')).toBeVisible()
    await expect(page.getByText('Укажите email')).toBeVisible()
    await expect(page.getByText('Адрес должен быть от 5 до 300 символов')).toBeVisible()

    await page.getByTestId('field-name').fill('Иван Петров')
    await page.getByTestId('field-email').fill('e2e-buyer@example.com')
    await page.getByTestId('field-address').fill('Москва, Тверская улица, 1')
    await page.getByTestId('payment-card').check()

    await page.getByTestId('submit-order').click()

    await expect(page).toHaveURL(/\/orders\/TB-/)
    await expect(page.getByTestId('order-details')).toBeVisible()
    await expect(page.getByTestId('order-status')).toContainText('Новый')
    await expect(page.getByTestId('order-total')).toContainText(priceRe(498))
    // Корзина очищена после оформления.
    await expect(page.getByTestId('cart-count')).toHaveCount(0)
  })

  test('изменение количества в корзине пересчитывает сумму', async ({ page, request }) => {
    const res = await request.get(`/api/v1/products/${IN_STOCK_SLUG_2}`)
    expect(res.ok()).toBeTruthy()
    const { price_cents } = (await res.json()) as { price_cents: number }

    await page.goto(`/products/${IN_STOCK_SLUG_2}`)
    await page.getByTestId('add-to-cart').click()

    await page.goto('/cart')
    await expect(page.getByTestId('line-total')).toContainText(priceRe(price_cents / 100))

    await page.getByRole('button', { name: 'Увеличить количество' }).click()
    await expect(page.getByLabel('Количество', { exact: true })).toHaveValue('2')
    await expect(page.getByTestId('line-total')).toContainText(priceRe((price_cents * 2) / 100))
    await expect(page.getByTestId('cart-total')).toContainText(priceRe((price_cents * 2) / 100))
  })

  test('отслеживание заказа по номеру и email', async ({ page, request }) => {
    // Заказ создаём напрямую через API — так быстрее и независимее от UI.
    const res = await request.post('/api/v1/orders', {
      data: {
        customer: {
          name: 'Ева Следова',
          email: 'e2e-track@example.com',
          phone: '+79000000000',
          address: 'Санкт-Петербург, Невский проспект, 1',
        },
        comment: '',
        payment_method: 'cod',
        items: [{ product_slug: IN_STOCK_SLUG, quantity: 1 }],
      },
    })
    expect(res.status()).toBe(201)
    const order = (await res.json()) as { number: string }

    await page.goto('/track')

    // Пустая форма — подсказка, а не переход.
    await page.getByTestId('track-submit').click()
    await expect(page.getByText('Заполните номер заказа и email')).toBeVisible()
    await expect(page).toHaveURL(/\/track$/)

    await page.getByTestId('track-number').fill(order.number)
    await page.getByTestId('track-email').fill('e2e-track@example.com')
    await page.getByTestId('track-submit').click()

    // К номеру добавляется ?email= — якорь конца строки не используем.
    await expect(page).toHaveURL(new RegExp(`/orders/${order.number}`))
    await expect(page.getByTestId('order-details')).toBeVisible()
    await expect(page.getByTestId('order-status')).toContainText('Новый')
    await expect(page.getByTestId('order-total')).toContainText(priceRe(249))
  })

  test('товар без остатка нельзя добавить в корзину', async ({ page }) => {
    await page.goto(`/products/${SOLD_OUT_SLUG}`)

    await expect(page.getByTestId('stock-note')).toHaveText('Нет в наличии')
    const button = page.getByTestId('add-to-cart')
    await expect(button).toBeDisabled()
    await expect(button).toHaveText('Нет в наличии')
    await expect(page.getByTestId('cart-count')).toHaveCount(0)
  })
})
