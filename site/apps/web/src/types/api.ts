export type ApiEnvelope<T> = {
  success: boolean
  message: string
  data: T
  errors: Record<string, string[]> | null
}

export type Category = {
  id: string
  name: string
  slug: string
  created_at: string
  updated_at: string
}

export type Product = {
  id: string
  category_id: string
  category_slug?: string
  name: string
  slug: string
  description: string | null
  price: string
  created_at: string
  updated_at: string
}

export type PageMeta = {
  page: number
  per_page: number
  total: number
  total_pages: number
}

export type PaginatedProducts = {
  items: Product[]
  meta: PageMeta
}

export type ProductListParams = {
  page?: number
  per_page?: number
  category_slug?: string
  q?: string
}

export type CreateProductInput = {
  category_id: string
  name: string
  slug: string
  description?: string | null
  price: string
}

export type UpdateProductInput = {
  category_id?: string
  name?: string
  slug?: string
  description?: string | null
  price?: string
}

export type CreateCategoryInput = {
  name: string
  slug: string
}

export type UpdateCategoryInput = {
  name?: string
  slug?: string
}

export type Permission = {
  resource: string
  action: string
}

export type PublicUser = {
  id: string
  name: string
  email: string
  roles: string[]
  permissions: Permission[]
  prestige: PrestigeStatus
}

export type AuthResponse = {
  user: PublicUser
  token: string
}

export type LoginInput = {
  email: string
  password: string
}

export type RegisterInput = {
  name: string
  email: string
  password: string
}

export type AdminResource =
  | "categories"
  | "products"
  | "user_prestige"
  | "payments"

export type PermissionAction = "create" | "read" | "update" | "delete"

export type PrestigeStatus = {
  active: boolean
  expires_at?: string | null
}

export type CreateOrderItemInput = {
  product_id: string
  quantity: number
}

export type CreateOrderInput = {
  items: CreateOrderItemInput[]
}

export type CreateOrderResponse = {
  order_number: string
  qr_payload: string
  status: "pending" | "paid" | "cancelled"
  subtotal: string
  discount_amount: string
  total: string
  prestige_applied: boolean
}

export type DashboardStats = {
  total_sales: string
  total_orders: number
  pending_orders: number
  total_products: number
  total_users: number
  active_prestige: number
}

export type Order = {
  id: string
  order_number: string
  status: "pending" | "paid" | "cancelled"
  subtotal: string
  discount_amount: string
  total: string
  qr_payload: string
  had_prestige_at_checkout: boolean
  created_at: string
}