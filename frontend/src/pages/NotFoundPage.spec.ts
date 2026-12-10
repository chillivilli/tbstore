import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import NotFoundPage from '@/pages/NotFoundPage.vue'
import { testStubs } from '@/test/stubs'

describe('NotFoundPage', () => {
  it('объясняет, что страницы нет, и предлагает пути', () => {
    const wrapper = mount(NotFoundPage, { global: { stubs: testStubs } })

    expect(wrapper.text()).toContain('404')
    expect(wrapper.text()).toContain('Такой страницы нет')
    expect(wrapper.findAll('a')).toHaveLength(2)
  })
})
