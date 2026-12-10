import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import BrushIllustration from '@/components/BrushIllustration.vue'

describe('BrushIllustration', () => {
  it('рендерит svg с щетиной для каждого варианта', () => {
    for (const variant of ['electric', 'manual', 'kids', 'eco'] as const) {
      const wrapper = mount(BrushIllustration, { props: { variant } })
      expect(wrapper.find('svg').exists()).toBe(true)
      expect(wrapper.findAll('.bristle-line').length).toBeGreaterThan(0)
    }
  })

  it('по умолчанию рисует ручную щётку', () => {
    const wrapper = mount(BrushIllustration)
    expect(wrapper.find('svg').exists()).toBe(true)
  })

  it('применяет цвет ручки из пропа', () => {
    const wrapper = mount(BrushIllustration, { props: { color: '#FF0000' } })
    expect(wrapper.html()).toContain('#FF0000')
  })

  it('детская щётка с самой широкой щетиной', () => {
    const kids = mount(BrushIllustration, { props: { variant: 'kids' } })
    const manual = mount(BrushIllustration, { props: { variant: 'manual' } })
    expect(kids.findAll('.bristle-line')).toHaveLength(7)
    expect(manual.findAll('.bristle-line')).toHaveLength(4)
  })

  it('включает анимацию только с prop animated', () => {
    expect(mount(BrushIllustration, { props: { animated: true } }).find('svg').classes()).toContain(
      'brush-animated',
    )
    expect(mount(BrushIllustration).find('svg').classes()).not.toContain('brush-animated')
  })
})
