import { mount, type VueWrapper } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import TrackPage from '@/pages/TrackPage.vue'
import router from '@/router'

let wrapper: VueWrapper | undefined

beforeEach(async () => {
  await router.push('/')
})

afterEach(() => {
  wrapper?.unmount()
  wrapper = undefined
})

function mountTrack(): VueWrapper {
  wrapper = mount(TrackPage, { global: { plugins: [router, createPinia()] } })
  return wrapper
}

describe('TrackPage', () => {
  it('требует номер и email', async () => {
    const w = mountTrack()
    // happy-dom не синтезирует submit по клику — отправляем форму напрямую.
    await w.find('form').trigger('submit')

    expect(w.text()).toContain('Заполните номер заказа и email')
    expect(router.currentRoute.value.name).not.toBe('order')
  })

  it('переходит на страницу заказа с номером и email', async () => {
    const w = mountTrack()
    await w.find('[data-testid="track-number"]').setValue('TB-261210-ABCDEF')
    await w.find('[data-testid="track-email"]').setValue('ivan@example.com')
    // happy-dom не синтезирует submit по клику — отправляем форму напрямую.
    await w.find('form').trigger('submit')

    await vi.waitFor(() => {
      expect(router.currentRoute.value.name).toBe('order')
      expect(router.currentRoute.value.params.number).toBe('TB-261210-ABCDEF')
      expect(router.currentRoute.value.query.email).toBe('ivan@example.com')
    })
  })

  it('обрезает пробелы вокруг значений', async () => {
    const w = mountTrack()
    await w.find('[data-testid="track-number"]').setValue('  TB-1  ')
    await w.find('[data-testid="track-email"]').setValue(' a@b.c ')
    // happy-dom не синтезирует submit по клику — отправляем форму напрямую.
    await w.find('form').trigger('submit')

    await vi.waitFor(() => {
      expect(router.currentRoute.value.params.number).toBe('TB-1')
      expect(router.currentRoute.value.query.email).toBe('a@b.c')
    })
  })
})
