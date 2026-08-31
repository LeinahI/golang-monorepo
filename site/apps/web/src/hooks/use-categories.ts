import { useQuery } from "@tanstack/react-query"

import { fetchCategories } from "@/api/categories"
import { queryKeys } from "@/hooks/query-keys"

export function useCategories() {
  return useQuery({
    queryKey: queryKeys.categories,
    queryFn: fetchCategories,
  })
}