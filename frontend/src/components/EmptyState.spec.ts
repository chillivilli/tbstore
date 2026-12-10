import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import { h } from 'vue'

import EmptyState from '@/components/EmptyState.vue'

describe('EmptyState', () => {
  it('показывает заголовок и текст', () => {
    const wrapper = mount(EmptyState, {
      props: { title: 'Пусто', text: 'Добавьте товары' },
    })
    expect(wrapper.find('h2').text()).toBe('Пусто')
    expect(wrapper.text()).toContain('Добавьте товары')
  })

  it('текст необязателен', () => {
    const wrapper = mount(EmptyState, { props: { title: 'Пусто' } })
    expect(wrapper.findAll('p')).toHaveLength(0)
  })

  it('рендерит слот с действием', () => {
    const wrapper = mount(EmptyState, {
      props: { title: 'Пусто' },
      slots: { default: () => h('button', 'Действие') },
    })
    expect(wrapper.find('button').text()).toBe('Действие')
  })
})
