import { useState } from "react"

import { Tabs, TabsList, TabsTrigger } from "@workspace/ui/components/tabs"
import { Badge } from "@workspace/ui/components/badge"
import { Button } from "@workspace/ui/components/button"
import { ProductGrid } from "@/features/catalog/product-grid"
import { useCategories } from "@/hooks/use-categories"
import { useProducts } from "@/hooks/use-products"
import { useCartStore } from "@/stores/cart-store"
import { useAuthStore } from "@/stores/auth-store"

export function CatalogPage() {
  const user = useAuthStore((s) => s.user)
  const cartCount = useCartStore((s) => s.totalItems())

  const [categorySlug, setCategorySlug] = useState<string>("")
  const [page, setPage] = useState(1)

  const { data: categories = [], isLoading: categoriesLoading } =
    useCategories()
  const { data, isLoading, isError, error } = useProducts({
    page,
    per_page: 15,
    category_slug: categorySlug || undefined,
  })

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-semibold">Shop</h1>
          <p className="text-sm text-muted-foreground">
            Browse products from the Go API
          </p>
        </div>
        {user && <Badge variant="outline">Cart: {cartCount} item(s)</Badge>}
      </div>

      <Tabs
        value={categorySlug || "all"}
        onValueChange={(v) => {
          setCategorySlug(v === "all" ? "" : v)
          setPage(1)
        }}
      >
        <TabsList>
          <TabsTrigger value="all" disabled={categoriesLoading}>
            All
          </TabsTrigger>
          {categories.map((c) => (
            <TabsTrigger key={c.id} value={c.slug}>
              {c.name}
            </TabsTrigger>
          ))}
        </TabsList>
      </Tabs>

      {isError && (
        <p className="text-sm text-destructive">
          {(error as Error).message ?? "Failed to load products"}
        </p>
      )}

      <ProductGrid products={data?.items ?? []} isLoading={isLoading} />

      {data && data.meta.total_pages > 1 && (
        <div className="flex items-center justify-center gap-2">
          <Button
            variant="outline"
            disabled={page <= 1}
            onClick={() => setPage((p) => p - 1)}
          >
            Previous
          </Button>
          <span className="text-sm text-muted-foreground">
            Page {data.meta.page} of {data.meta.total_pages}
          </span>
          <Button
            variant="outline"
            disabled={page >= data.meta.total_pages}
            onClick={() => setPage((p) => p + 1)}
          >
            Next
          </Button>
        </div>
      )}
    </div>
  )
}
