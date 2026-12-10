// Типы повторяют JSON-контракт бэкенда (backend/internal/domain).

export interface Category {
  id: number
  slug: string
  name: string
  description: string
  position: number
}

export interface Product {
  id: number
  slug: string
  name: string
  brand: string
  description: string
  category_slug: string
  price_cents: number
  old_price_cents: number | null
  currency: string
  rating: number
  reviews_count: number
  stock: number
  features: string[]
  color: string
  is_new: boolean
  created_at: string
}

export interface ProductList {
  items: Product[]
  total: number
  page: number
  page_size: number
  total_pages: number
}

export type SortOption = 'newest' | 'price_asc' | 'price_desc' | 'rating' | 'popular'

// Варианты SVG-иллюстрации щётки (по категориям каталога).
export type BrushVariant = 'electric' | 'manual' | 'kids' | 'eco'

// ProductQuery — параметры каталога в «человеческих» единицах:
// цены в рублях, как их принимает API.
export interface ProductQuery {
  category?: string
  search?: string
  brands?: string[]
  min_price?: number
  max_price?: number
  in_stock?: boolean
  sort?: SortOption
  page?: number
  page_size?: number
}

export type OrderStatus = 'new' | 'confirmed' | 'cancelled'

export interface Customer {
  name: string
  email: string
  phone: string
  address: string
}

export interface OrderItem {
  product_slug: string
  name: string
  price_cents: number
  quantity: number
  subtotal_cents: number
}

export interface Order {
  id: number
  number: string
  status: OrderStatus
  customer: Customer
  comment: string
  payment_method: string
  items: OrderItem[]
  total_cents: number
  created_at: string
}

export interface OrderItemInput {
  product_slug: string
  quantity: number
}

export interface OrderInput {
  customer: Customer
  comment: string
  payment_method: string
  items: OrderItemInput[]
}

export interface ApiFieldError {
  field: string
  message: string
}

export interface ApiErrorBody {
  error: {
    code: string
    message: string
    fields?: ApiFieldError[]
  }
}
