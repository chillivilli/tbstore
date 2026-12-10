import { expect, test } from '@playwright/test'

test.describe('Страницы ошибок', () => {
  test('несуществующий URL → 404', async ({ page }) => {
    await page.goto('/zuby-eshche-raz')

    await expect(page.getByRole('heading', { name: 'Такой страницы нет' })).toBeVisible()
    await expect(page.getByText('404')).toBeVisible()

    // Навигация из 404 работает.
    await page.getByRole('link', { name: 'В каталог' }).click()
    await expect(page).toHaveURL(/\/catalog$/)
  })

  test('несуществующий товар → «Товар не найден»', async ({ page }) => {
    await page.goto('/products/no-such-product')

    await expect(page.getByRole('heading', { name: 'Товар не найден' })).toBeVisible()
    await page.getByRole('link', { name: 'В каталог' }).click()
    await expect(page).toHaveURL(/\/catalog$/)
  })
})
