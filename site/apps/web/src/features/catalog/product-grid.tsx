import { useEffect, useRef, useState } from "react"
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

function useColumnCount() {
  const [columns, setColumns] = useState(1)

  useEffect(() => {
    const media = window.matchMedia("(min-width: 768px)")
    const update = () => setColumns(media.matches ? 3 : 1)
    update()
    media.addEventListener("change", update)
    return () => media.removeEventListener("change", update)
  }, [])

  return columns
}

export function ProductGrid({ products, isLoading }: Props) {
  "use no memo"

  const parentRef = useRef<HTMLDivElement>(null)
  const columns = useColumnCount()
  const rowCount = Math.ceil(products.length / columns)

  // TanStack Virtual opts out of React Compiler memoization by design.
  // eslint-disable-next-line react-hooks/incompatible-library -- useVirtualizer returns unstable function refs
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
