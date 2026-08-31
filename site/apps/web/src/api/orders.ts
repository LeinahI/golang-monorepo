import { apiClient, unwrap } from "@/api/client"
import type {
  ApiEnvelope,
  CreateOrderInput,
  CreateOrderResponse,
  Order,
  OrderSummary,
} from "@/types/api"

export function createOrder(input: CreateOrderInput) {
  return unwrap(
    apiClient.post<ApiEnvelope<CreateOrderResponse>>("/api/v1/orders", input),
  )
}

export function fetchOrder(orderNumber: string) {
  return unwrap(
    apiClient.get<ApiEnvelope<Order>>(`/api/v1/orders/${orderNumber}`),
  )
}

export function confirmOrderPayment(orderNumber: string) {
  return unwrap(
    apiClient.patch<ApiEnvelope<Order>>(`/api/v1/orders/${orderNumber}/pay`),
  )
}

export function cancelOrder(orderNumber: string) {
  return unwrap(
    apiClient.patch<ApiEnvelope<Order>>(
      `/api/v1/orders/${orderNumber}/cancel`,
    ),
  )
}

export function fetchAdminOrders(status?: "pending" | "paid" | "cancelled") {
  return unwrap(
    apiClient.get<ApiEnvelope<OrderSummary[]>>("/api/v1/admin/orders", {
      params: status ? { status } : undefined,
    }),
  )
}
