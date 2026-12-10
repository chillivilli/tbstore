// Фабрики тестовых данных. Файл исключён из покрытия.

import type { Category, Order, Product, ProductList } from '@/types'

export function makeProduct(overrides: Partial<Product> = {}): Product {
  return {
    id: 1,
    slug: 'vibrato-sonic-one',
    name: 'Vibrato Sonic One',
    brand: 'Vibrato',
    description: 'Звуковая щётка с пятью режимами и таймером на две минуты.',
    category_slug: 'electric',
    price_cents: 499000,
    old_price_cents: 599000,
    currency: 'RUB',
    rating: 4.7,
    reviews_count: 128,
    stock: 12,
    features: ['5 режимов', 'Таймер-индикатор', 'Влагозащищённая'],
    color: '#0EA5A4',
    is_new: true,
    created_at: '2026-11-01T10:00:00Z',
    ...overrides,
  }
}

export function makeProductList(
  items: Product[],
  overrides: Partial<ProductList> = {},
): ProductList {
  return {
    items,
    total: items.length,
    page: 1,
    page_size: 12,
    total_pages: 1,
    ...overrides,
  }
}

export function makeCategory(overrides: Partial<Category> = {}): Category {
  return {
    id: 1,
    slug: 'electric',
    name: 'Электрические щётки',
    description: 'Звуковые и вибрационные щётки.',
    position: 1,
    ...overrides,
  }
}

export function makeOrder(overrides: Partial<Order> = {}): Order {
  return {
    id: 1,
    number: 'TB-261210-ABCDEF',
    status: 'new',
    customer: {
      name: 'Иван Петров',
      email: 'ivan@example.com',
      phone: '+7 900 000-00-00',
      address: 'Москва, Тверская улица, 1',
    },
    comment: '',
    payment_method: 'card',
    items: [
      {
        product_slug: 'vibrato-sonic-one',
        name: 'Vibrato Sonic One',
        price_cents: 499000,
        quantity: 2,
        subtotal_cents: 998000,
      },
    ],
    total_cents: 998000,
    created_at: '2026-12-10T10:00:00Z',
    ...overrides,
  }
}
