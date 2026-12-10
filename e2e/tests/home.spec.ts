import { expect, test } from '@playwright/test'

test.describe('Главная страница', () => {
  test('герой, категории и товарные подборки', async ({ page }) => {
    await page.goto('/')

    await expect(page.getByRole('heading', { level: 1 })).toHaveText(
      'Щётки, которые подходят именно вам',
    )
    await expect(page.locator('#categories a')).toHaveCount(4)
    // Новинки (4) + Популярное (4).
    await expect(page.locator('[data-testid="product-card"]')).toHaveCount(8)
    await expect(page.getByRole('heading', { name: 'Новинки' })).toBeVisible()
    await expect(page.getByRole('heading', { name: 'Популярное' })).toBeVisible()
  })

  test('CTA ведёт в каталог', async ({ page }) => {
    await page.goto('/')
    await page.getByRole('link', { name: 'Смотреть каталог' }).click()
    await expect(page).toHaveURL(/\/catalog$/)
    // level: 1 — в футере есть свой h2 «Каталог», без уровня строгий режим спотыкается.
    await expect(page.getByRole('heading', { level: 1, name: 'Каталог' })).toBeVisible()
  })

  test('переключение светлой и тёмной темы', async ({ page }) => {
    await page.goto('/')

    const html = page.locator('html')
    const before = await html.getAttribute('data-theme')
    expect(before).toBeTruthy()

    await page.getByTestId('theme-toggle').click()

    await expect(html).not.toHaveAttribute('data-theme', before!)
    const stored = await page.evaluate(() => localStorage.getItem('penka.theme'))
    expect(stored).not.toBe(before)
  })
})
