import { apiClient, unwrap } from "@/api/client"
import type {
  ApiEnvelope,
  Category,
  CreateCategoryInput,
  PaginatedProducts,
  UpdateCategoryInput,
} from "@/types/api"

export function fetchCategories() {
  return unwrap(
    apiClient.get<ApiEnvelope<Category[]>>("/api/v1/categories"),
  )
}

export function fetchCategoryProducts(
  slug: string,
  params: { page?: number; per_page?: number; q?: string } = {},
) {
  return unwrap(
    apiClient.get<ApiEnvelope<PaginatedProducts>>(
      `/api/v1/categories/${slug}/products`,
      { params },
    ),
  )
}

export function createCategory(input: CreateCategoryInput) {
  return unwrap(
    apiClient.post<ApiEnvelope<Category>>("/api/v1/categories", input),
  )
}

export function updateCategory(id: string, input: UpdateCategoryInput) {
  return unwrap(
    apiClient.patch<ApiEnvelope<Category>>(`/api/v1/categories/${id}`, input),
  )
}

export function deleteCategory(id: string) {
  return unwrap(
    apiClient.delete<ApiEnvelope<null>>(`/api/v1/categories/${id}`),
  )
}