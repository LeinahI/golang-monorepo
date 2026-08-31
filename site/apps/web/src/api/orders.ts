import { apiClient, unwrap } from "@/api/client"
import type { ApiEnvelope, CreateOrderInput, CreateOrderResponse } from "@/types/api"

export function createOrder(input: CreateOrderInput) {
  return unwrap(
    apiClient.post<ApiEnvelope<CreateOrderResponse>>("/api/v1/orders", input),
  )
}

export function fetchOrder(orderNumber: string) {
  return unwrap(
    apiClient.get<ApiEnvelope<import("@/types/api").Order>>(
      `/api/v1/orders/${orderNumber}`,
    ),
  )
}