import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import PriceTag from '@/components/PriceTag.vue'

describe('PriceTag', () => {
  it('показывает цену без скидки', () => {
    const wrapper = mount(PriceTag, { props: { priceCents: 499000 } })
    expect(wrapper.text()).toContain('₽')
    expect(wrapper.find('[data-testid="discount-badge"]').exists()).toBe(false)
  })

  it('показывает старую цену и бейдж скидки', () => {
    const wrapper = mount(PriceTag, { props: { priceCents: 499000, oldPriceCents: 599000 } })
    const badge = wrapper.find('[data-testid="discount-badge"]')
    expect(badge.exists()).toBe(true)
    expect(badge.text()).toBe('−17%')
    expect(wrapper.find('.line-through').exists()).toBe(true)
  })

  it('не показывает бейдж, если «старая» цена не выше', () => {
    const wrapper = mount(PriceTag, { props: { priceCents: 500000, oldPriceCents: 400000 } })
    expect(wrapper.find('[data-testid="discount-badge"]').exists()).toBe(false)
  })
})
