import { nextTick } from 'vue'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it } from 'vitest'

import { useThemeStore } from '@/stores/theme'

beforeEach(() => {
  localStorage.clear()
  document.documentElement.dataset.theme = 'light'
  setActivePinia(createPinia())
})

describe('theme store', () => {
  it('берёт тему из data-theme документа', () => {
    document.documentElement.dataset.theme = 'dark'
    setActivePinia(createPinia())
    expect(useThemeStore().theme).toBe('dark')
  })

  it('переключает тему и синхронизирует DOM', async () => {
    const theme = useThemeStore()
    expect(theme.theme).toBe('light')

    theme.toggle()
    await nextTick()
    expect(theme.theme).toBe('dark')
    expect(document.documentElement.dataset.theme).toBe('dark')

    theme.toggle()
    await nextTick()
    expect(document.documentElement.dataset.theme).toBe('light')
  })

  it('сохраняет выбор в localStorage', async () => {
    const theme = useThemeStore()
    theme.toggle()
    await nextTick()
    expect(localStorage.getItem('penka.theme')).toBe('dark')
  })
})
