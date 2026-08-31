import { apiClient, unwrap } from "@/api/client"
import type { ApiEnvelope } from "@/types/api"

export type ServerCartItem = {
  product_id: string
  product_name: string
  product_slug: string
  price: string
  stock: number
  quantity: number
}

export function fetchCart() {
  return unwrap(
    apiClient.get<ApiEnvelope<ServerCartItem[]>>("/api/v1/cart"),
  )
}

export function syncCart(items: { product_id: string; quantity: number }[]) {
  return unwrap(
    apiClient.put<ApiEnvelope<ServerCartItem[]>>("/api/v1/cart", { items }),
  )
}