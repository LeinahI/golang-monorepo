/* Step 07: Add createProduct, updateProduct, deleteProduct here for cashier CRUD. */
import { apiClient, unwrap } from "@/api/client"
import type { PaginatedProducts, ProductListParams } from "@/types/api"

export function fetchProducts(params: ProductListParams = {}) {
  return unwrap(
    apiClient.get<import("@/types/api").ApiEnvelope<PaginatedProducts>>("/api/v1/products", {
      params,
    }),
  )
}