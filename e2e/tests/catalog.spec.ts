import { expect, test } from '@playwright/test'

import { firstPrice } from './helpers'

test.describe('Каталог', () => {
  test('фильтр по категории применяется из URL', async ({ page }) => {
    await page.goto('/catalog?category=electric')

    await expect(page.getByTestId('category-electric')).toBeChecked()
    await expect(page.getByTestId('results-count')).toContainText('Найдено')
    await expect(page.locator('[data-testid="product-card"]').first()).toBeVisible()
  })

  test('поиск с дебаунсом обновляет URL и результаты', async ({ page }) => {
    await page.goto('/catalog')

    await page.getByTestId('search-input').fill('PureSoft')
    await expect(page).toHaveURL(/search=PureSoft/)
    await expect(page.getByTestId('results-count')).toContainText('Найдено')
    // Сетка остаётся старой во время обновления — ждём конец загрузки.
    await expect(page.getByTestId('product-grid')).toHaveAttribute('aria-busy', 'false')

    // Все выданные товары принадлежат бренду PureSoft.
    const cards = page.locator('[data-testid="product-card"]')
    const count = await cards.count()
    expect(count).toBeGreaterThan(0)
    for (const text of await cards.allInnerTexts()) {
      expect(text).toContain('PureSoft')
    }
  })

  test('сортировка по цене по возрастанию', async ({ page }) => {
    await page.goto('/catalog?sort=price_asc')

    await expect(page.getByTestId('sort-select')).toHaveValue('price_asc')
    await expect(page.getByTestId('product-grid')).toHaveAttribute('aria-busy', 'false')
    const prices = (await page.locator('[data-testid="product-card"]').allInnerTexts()).map(
      firstPrice,
    )
    expect(prices.length).toBeGreaterThan(1)
    for (let i = 1; i < prices.length; i++) {
      expect(prices[i]!).toBeGreaterThanOrEqual(prices[i - 1]!)
    }
  })

  test('фильтр по бренду: чекбокс DentPro даёт только его товары', async ({ page }) => {
    await page.goto('/catalog')

    await page.getByTestId('brand-DentPro').check()
    await expect(page).toHaveURL(/brands=DentPro/)
    await expect(page.getByTestId('product-grid')).toHaveAttribute('aria-busy', 'false')
    await expect(page.getByTestId('results-count')).toContainText('3 товара')

    const names = await page.locator('[data-testid="product-card"]').allInnerTexts()
    expect(names).toHaveLength(3)
    for (const text of names) {
      expect(text).toContain('DentPro')
    }
  })

  test('пагинация: по 12 товаров на странице', async ({ page }) => {
    await page.goto('/catalog')

    await expect(page.getByTestId('results-count')).toContainText('24')
    await expect(page.locator('[data-testid="product-card"]')).toHaveCount(12)
    await expect(page.getByRole('button', { name: 'Предыдущая страница' })).toBeDisabled()

    await page.getByRole('button', { name: 'Следующая страница' }).click()
    await expect(page).toHaveURL(/page=2/)
    await expect(page.getByTestId('product-grid')).toHaveAttribute('aria-busy', 'false')
    await expect(page.locator('[data-testid="product-card"]')).toHaveCount(12)
    await expect(page.getByRole('button', { name: 'Следующая страница' })).toBeDisabled()
  })

  test('фильтры «в наличии» и цена до 1000 ₽', async ({ page }) => {
    await page.goto('/catalog')

    await page.getByTestId('in-stock').check()
    await expect(page).toHaveURL(/in_stock=true/)

    await page.getByTestId('max-price').fill('1000')
    await expect(page).toHaveURL(/max_price=1000/)
    await expect(page.getByTestId('product-grid')).toHaveAttribute('aria-busy', 'false')

    const prices = (await page.locator('[data-testid="product-card"]').allInnerTexts()).map(
      firstPrice,
    )
    expect(prices.length).toBeGreaterThan(0)
    for (const price of prices) {
      expect(price).toBeLessThanOrEqual(1000)
    }
  })

  test('пустой результат и сброс фильтров', async ({ page }) => {
    await page.goto('/catalog')

    await page.getByTestId('search-input').fill('кзкзкзкз')
    await expect(page.getByRole('heading', { name: 'Ничего не нашлось' })).toBeVisible()

    // Кнопка есть и в сайдбаре, и в пустом состоянии — берём сайдбарную по testid.
    await page.getByTestId('reset-filters').click()
    await expect(page).toHaveURL(/\/catalog$/)
    await expect(page.locator('[data-testid="product-card"]')).toHaveCount(12)
  })
})
