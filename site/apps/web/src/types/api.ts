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
  
  /** Placeholder for Step 06+ */
  export type UserRole = "super_admin" | "cashier" | "user"

  export type PublicUser = {
    id: string
    name: string
    email: string
    role: UserRole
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