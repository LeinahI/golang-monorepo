import { apiClient, unwrap } from "@/api/client"
import type { Category } from "@/types/api"

export function fetchCategories() {
  return unwrap(
    apiClient.get<import("@/types/api").ApiEnvelope<Category[]>>(
      "/api/v1/categories"
    )
  )
}

export function fetchCategoryProducts(
  slug: string,
  params: { page?: number; per_page?: number; q?: string } = {}
) {
  return unwrap(
    apiClient.get<
      import("@/types/api").ApiEnvelope<import("@/types/api").PaginatedProducts>
    >(`/api/v1/categories/${slug}/products`, { params })
  )
}
