import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"

import { fetchCart, syncCart } from "@/api/cart"

export function useServerCart() {
  return useQuery({
    queryKey: ["cart"],
    queryFn: fetchCart,
  })
}

export function useSyncCart() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: syncCart,
    onSuccess: () => qc.invalidateQueries({ queryKey: ["cart"] }),
  })
}