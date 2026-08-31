export const queryKeys = {
    categories: ["categories"] as const,
    products: (params: Record<string, unknown>) => ["products", params] as const,
    categoryProducts: (slug: string, params: Record<string, unknown>) =>
      ["category-products", slug, params] as const,
  }