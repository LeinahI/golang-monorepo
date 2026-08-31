import { apiClient, unwrap } from "@/api/client"
import type {
  ApiEnvelope,
  CreateProductInput,
  PaginatedProducts,
  Product,
  ProductListParams,
  UpdateProductInput,
} from "@/types/api"

export function fetchProducts(params: ProductListParams = {}) {
  return unwrap(
    apiClient.get<ApiEnvelope<PaginatedProducts>>("/api/v1/products", {
      params,
    }),
  )
}

export function createProduct(input: CreateProductInput) {
  return unwrap(
    apiClient.post<ApiEnvelope<Product>>("/api/v1/products", input),
  )
}

export function updateProduct(id: string, input: UpdateProductInput) {
  return unwrap(
    apiClient.patch<ApiEnvelope<Product>>(`/api/v1/products/${id}`, input),
  )
}

export function deleteProduct(id: string) {
  return unwrap(
    apiClient.delete<ApiEnvelope<null>>(`/api/v1/products/${id}`),
  )
}