import { useMutation, useQueryClient } from "@tanstack/react-query"
import { notify } from "@/lib/notify"
import {
  createProduct,
  deleteProduct,
  updateProduct,
} from "@/api/products"
import { queryKeys } from "@/hooks/query-keys"
import type { UpdateProductInput } from "@/types/api"

export function useCreateProduct() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: createProduct,
    onSuccess: (product) => {
      qc.invalidateQueries({ queryKey: queryKeys.productsRoot })
      notify.created("Product", product.name)
    },
    onError: (err) =>
      notify.error("Could not create product", err instanceof Error ? err.message : undefined),
  })
}

export function useUpdateProduct() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ id, input }: { id: string; input: UpdateProductInput }) =>
      updateProduct(id, input),
    onSuccess: (product) => {
      qc.invalidateQueries({ queryKey: queryKeys.productsRoot })
      notify.updated("Product", product.name)
    },
    onError: (err) =>
      notify.error("Could not update product", err instanceof Error ? err.message : undefined),
  })
}

export function useDeleteProduct() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: deleteProduct,
    onSuccess: (_data, productId) => {
      qc.invalidateQueries({ queryKey: queryKeys.productsRoot })
      notify.deleted("Product", productId)
    },
    onError: (err) =>
      notify.error("Could not delete product", err instanceof Error ? err.message : undefined),
  })
}