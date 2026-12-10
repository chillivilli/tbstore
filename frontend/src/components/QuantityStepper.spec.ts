import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import QuantityStepper from '@/components/QuantityStepper.vue'

function mountStepper(props: { modelValue: number; max?: number; min?: number }) {
  return mount(QuantityStepper, { props })
}

describe('QuantityStepper', () => {
  it('блокирует уменьшение на минимуме', () => {
    const wrapper = mountStepper({ modelValue: 1, max: 5 })
    expect(wrapper.find('button[aria-label="Уменьшить количество"]').attributes('disabled')).toBeDefined()
  })

  it('блокирует увеличение на максимуме', () => {
    const wrapper = mountStepper({ modelValue: 5, max: 5 })
    expect(wrapper.find('button[aria-label="Увеличить количество"]').attributes('disabled')).toBeDefined()
  })

  it('эмитит увеличение и уменьшение', async () => {
    const wrapper = mountStepper({ modelValue: 2, max: 5 })

    await wrapper.find('button[aria-label="Увеличить количество"]').trigger('click')
    await wrapper.find('button[aria-label="Уменьшить количество"]').trigger('click')

    // Проп не обновляется: + даёт 3, − считает от исходных 2 и даёт 1.
    expect(wrapper.emitted('update:modelValue')).toEqual([[3], [1]])
  })

  it('клампит введённое значение', async () => {
    const wrapper = mountStepper({ modelValue: 2, max: 3, min: 1 })

    await wrapper.find('input').setValue('9')
    expect(wrapper.emitted('update:modelValue')?.at(-1)).toEqual([3])

    await wrapper.find('input').setValue('0')
    expect(wrapper.emitted('update:modelValue')?.at(-1)).toEqual([1])
  })

  it('игнорирует нечисловой ввод', async () => {
    const wrapper = mountStepper({ modelValue: 2, max: 5 })
    await wrapper.find('input').setValue('abc')
    expect(wrapper.emitted('update:modelValue')).toBeUndefined()
  })
})
