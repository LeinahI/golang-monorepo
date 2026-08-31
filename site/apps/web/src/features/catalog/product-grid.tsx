import { useRef } from "react"
import { useVirtualizer } from "@tanstack/react-virtual"

import { Skeleton } from "@workspace/ui/components/skeleton"
import type { Product } from "@/types/api"
import { ProductCard } from "@/features/catalog/product-card"

const ROW_HEIGHT = 320
const GAP = 16

type Props = {
  products: Product[]
  isLoading?: boolean
}

export function ProductGrid({ products, isLoading }: Props) {
  const parentRef = useRef<HTMLDivElement>(null)

  // 3 columns on md+, 1 on mobile — virtualize by row
  const columns =
    typeof window !== "undefined" && window.innerWidth >= 768 ? 3 : 1
  const rowCount = Math.ceil(products.length / columns)

  const virtualizer = useVirtualizer({
    count: isLoading ? 3 : rowCount,
    getScrollElement: () => parentRef.current,
    estimateSize: () => ROW_HEIGHT + GAP,
    overscan: 2,
  })

  if (!isLoading && products.length === 0) {
    return (
      <p className="py-12 text-center text-muted-foreground">
        No products found.
      </p>
    )
  }

  return (
    <div ref={parentRef} className="h-[70vh] overflow-auto">
      <div style={{ height: virtualizer.getTotalSize(), position: "relative" }}>
        {virtualizer.getVirtualItems().map((virtualRow) => {
          const startIndex = virtualRow.index * columns
          const rowProducts = products.slice(startIndex, startIndex + columns)

          return (
            <div
              key={virtualRow.key}
              className="absolute left-0 grid w-full grid-cols-1 gap-4 md:grid-cols-3"
              style={{
                height: virtualRow.size,
                transform: `translateY(${virtualRow.start}px)`,
              }}
            >
              {isLoading
                ? Array.from({ length: columns }).map((_, i) => (
                    <Skeleton key={i} className="h-[300px] rounded-xl" />
                  ))
                : rowProducts.map((product) => (
                    <ProductCard key={product.id} product={product} />
                  ))}
            </div>
          )
        })}
      </div>
    </div>
  )
}
