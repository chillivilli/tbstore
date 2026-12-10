// Общие заглушки для тестов. Дефолтные стабы VTU не рендерят слоты,
// поэтому RouterLink заменяем функциональным компонентом с <a>.

import { h, type Slots } from 'vue'

export const routerLinkStub = {
  name: 'RouterLinkStub',
  setup(_props: unknown, { slots, attrs }: { slots: Slots; attrs: Record<string, unknown> }) {
    return () => {
      const { to: _to, ...rest } = attrs
      return h('a', rest, slots.default?.())
    }
  },
}

export const testStubs = { RouterLink: routerLinkStub }
