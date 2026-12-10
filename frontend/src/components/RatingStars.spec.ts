import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import RatingStars from '@/components/RatingStars.vue'

function mountStars(props: { rating: number; reviews?: number; showValue?: boolean }) {
  return mount(RatingStars, { props })
}

describe('RatingStars', () => {
  it('рисует пять звёзд', () => {
    const wrapper = mountStars({ rating: 4 })
    expect(wrapper.findAll('svg')).toHaveLength(10) // 5 серых + 5 в закрашенном слое
  })

  it('задаёт ширину закрашенного слоя по рейтингу', () => {
    expect(mountStars({ rating: 4.5 }).find('span[style]')?.attributes('style')).toContain('90%')
    expect(mountStars({ rating: 5 }).find('span[style]')?.attributes('style')).toContain('100%')
    expect(mountStars({ rating: 0 }).find('span[style]')?.attributes('style')).toContain('0%')
  })

  it('клампит рейтинг вне диапазона', () => {
    expect(mountStars({ rating: 7 }).find('span[style]')?.attributes('style')).toContain('100%')
    expect(mountStars({ rating: -1 }).find('span[style]')?.attributes('style')).toContain('0%')
  })

  it('объявляет рейтинг для скринридеров', () => {
    expect(mountStars({ rating: 4.5 }).find('[role="img"]')?.attributes('aria-label')).toBe(
      'Рейтинг 4,5 из 5',
    )
  })

  it('показывает значение и число отзывов со склонением', () => {
    expect(mountStars({ rating: 4.7, reviews: 128, showValue: true }).text()).toBe(
      '4,7 · 128 отзывов',
    )
    expect(mountStars({ rating: 4.7, reviews: 1, showValue: true }).text()).toContain('1 отзыв')
    expect(mountStars({ rating: 4.7, reviews: 2, showValue: true }).text()).toContain('2 отзыва')
    expect(mountStars({ rating: 4.7, reviews: 11, showValue: true }).text()).toContain(
      '11 отзывов',
    )
  })

  it('без showValue не рисует текстовую часть', () => {
    expect(mountStars({ rating: 4.7 }).text()).toBe('')
  })
})
