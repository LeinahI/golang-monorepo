import { useMutation, useQueryClient } from "@tanstack/react-query"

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
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: queryKeys.productsRoot })
    },
  })
}

export function useUpdateProduct() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ id, input }: { id: string; input: UpdateProductInput }) =>
      updateProduct(id, input),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: queryKeys.productsRoot })
    },
  })
}

export function useDeleteProduct() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: deleteProduct,
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: queryKeys.productsRoot })
    },
  })
}