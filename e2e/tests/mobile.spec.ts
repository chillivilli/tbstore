import { expect, test } from '@playwright/test'

// Тесты только для мобильного проекта (Pixel 5).
test.describe('Мобильная версия', () => {
  test('главная корректно отображается на мобильном', async ({ page }) => {
    await page.goto('/')

    await expect(page.getByRole('heading', { level: 1 })).toBeVisible()
    await expect(page.getByRole('link', { name: 'Смотреть каталог' })).toBeVisible()
    await expect(page.locator('[data-testid="product-card"]').first()).toBeVisible()
  })

  test('панель фильтров каталога раскрывается', async ({ page }) => {
    await page.goto('/catalog')

    const toggle = page.getByRole('button', { name: 'Фильтры' })
    const panel = page.locator('aside[aria-label="Фильтры каталога"]')

    await expect(toggle).toBeVisible()
    await expect(panel).toBeHidden()

    await toggle.click()
    await expect(toggle).toHaveAttribute('aria-expanded', 'true')
    await expect(panel).toBeVisible()
    await expect(page.getByTestId('search-input')).toBeVisible()
    await expect(page.getByTestId('sort-select')).toBeVisible()
  })

  test('добавление товара в корзину из каталога', async ({ page }) => {
    // in_stock=true — все карточки точно с остатком.
    await page.goto('/catalog?in_stock=true')

    await page.locator('[data-testid="add-to-cart"]').first().click()
    await expect(page.getByTestId('cart-count')).toHaveText('1')
  })
})
