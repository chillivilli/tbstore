import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import Pagination from '@/components/Pagination.vue'

function mountPagination(page: number, totalPages: number) {
  return mount(Pagination, { props: { page, totalPages } })
}

describe('Pagination', () => {
  it('не рендерится при одной странице', () => {
    expect(mountPagination(1, 1).find('nav').exists()).toBe(false)
  })

  it('показывает все страницы, когда их мало', () => {
    const wrapper = mountPagination(1, 3)
    const buttons = wrapper.findAll('button').filter((b) => !b.attributes('aria-label'))
    expect(buttons.map((b) => b.text())).toEqual(['1', '2', '3'])
  })

  it('строит окно с ellipsis для длинного списка', () => {
    const wrapper = mountPagination(5, 10)
    const buttons = wrapper.findAll('button').filter((b) => !b.attributes('aria-label'))
    expect(buttons.map((b) => b.text())).toEqual(['1', '4', '5', '6', '10'])
    expect(wrapper.text()).toContain('…')
  })

  it('начинает и конец диапазона без ellipsis', () => {
    const wrapper = mountPagination(1, 10)
    const buttons = wrapper.findAll('button').filter((b) => !b.attributes('aria-label'))
    expect(buttons.map((b) => b.text())).toEqual(['1', '2', '3', '4', '10'])

    const last = mountPagination(10, 10)
    const lastButtons = last.findAll('button').filter((b) => !b.attributes('aria-label'))
    expect(lastButtons.map((b) => b.text())).toEqual(['1', '7', '8', '9', '10'])
  })

  it('эмитит смену страницы и не эмитит на текущей', async () => {
    const wrapper = mountPagination(2, 5)
    const buttons = wrapper.findAll('button').filter((b) => !b.attributes('aria-label'))

    await buttons[2].trigger('click') // страница 3
    await buttons[0].trigger('click') // страница 1
    await buttons[1].trigger('click') // страница 2 (текущая)

    expect(wrapper.emitted('change')).toEqual([[3], [1]])
  })

  it('блокирует стрелки на краях', () => {
    const first = mountPagination(1, 5)
    expect(first.find('button[aria-label="Предыдущая страница"]').attributes('disabled')).toBeDefined()
    expect(first.find('button[aria-label="Следующая страница"]').attributes('disabled')).toBeUndefined()

    const last = mountPagination(5, 5)
    expect(last.find('button[aria-label="Следующая страница"]').attributes('disabled')).toBeDefined()
  })

  it('стрелки эмитят соседние страницы', async () => {
    const wrapper = mountPagination(3, 5)
    await wrapper.find('button[aria-label="Следующая страница"]').trigger('click')
    await wrapper.find('button[aria-label="Предыдущая страница"]').trigger('click')
    expect(wrapper.emitted('change')).toEqual([[4], [2]])
  })

  it('помечает текущую страницу aria-current', () => {
    const wrapper = mountPagination(3, 5)
    const current = wrapper.find('[aria-current="page"]')
    expect(current.text()).toBe('3')
  })
})
