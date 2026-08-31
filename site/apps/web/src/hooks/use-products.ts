import { useQuery } from "@tanstack/react-query"

import { fetchProducts } from "@/api/products"
import { queryKeys } from "@/hooks/query-keys"
import type { ProductListParams } from "@/types/api"

export function useProducts(params: ProductListParams) {
  return useQuery({
    queryKey: queryKeys.products(params),
    queryFn: () => fetchProducts(params),
  })
}