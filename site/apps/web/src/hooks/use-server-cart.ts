import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"

import { fetchCart, syncCart, type ServerCartItem } from "@/api/cart"
import { useAuthStore } from "@/stores/auth-store"

export function useServerCart() {
  const token = useAuthStore((s) => s.token)
  return useQuery({
    queryKey: ["cart"],
    queryFn: fetchCart,
    enabled: !!token,
  })
}

type CartLineInput = { product_id: string; quantity: number }

export function buildCartSyncPayload(
  serverItems: ServerCartItem[],
  productId: string,
  delta = 1,
): CartLineInput[] {
  const existing = serverItems.find((i) => i.product_id === productId)
  if (existing) {
    return serverItems.map((i) =>
      i.product_id === productId
        ? { product_id: i.product_id, quantity: i.quantity + delta }
        : { product_id: i.product_id, quantity: i.quantity },
    )
  }
  return [
    ...serverItems.map((i) => ({
      product_id: i.product_id,
      quantity: i.quantity,
    })),
    { product_id: productId, quantity: delta },
  ]
}

export function useSyncCart() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: syncCart,
    onMutate: async (newItems) => {
      await qc.cancelQueries({ queryKey: ["cart"] })
      const previous = qc.getQueryData<ServerCartItem[]>(["cart"])
      const prevById = new Map((previous ?? []).map((i) => [i.product_id, i]))
      qc.setQueryData<ServerCartItem[]>(
        ["cart"],
        newItems.map((line) => {
          const existing = prevById.get(line.product_id)
          return existing
            ? { ...existing, quantity: line.quantity }
            : {
                product_id: line.product_id,
                product_name: "",
                product_slug: "",
                price: "0",
                quantity: line.quantity,
              }
        }),
      )
      return { previous }
    },
    onError: (_err, _vars, context) => {
      if (context?.previous) {
        qc.setQueryData(["cart"], context.previous)
      }
    },
    onSettled: () => qc.invalidateQueries({ queryKey: ["cart"] }),
  })
}

export function useCartItemCount() {
  const { data: items = [] } = useServerCart()
  return items.reduce((sum, i) => sum + i.quantity, 0)
}