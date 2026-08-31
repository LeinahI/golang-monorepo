import { useNavigate } from "react-router-dom"
import { Heart, ShoppingCart } from "lucide-react"

import { Badge } from "@workspace/ui/components/badge"
import { Button } from "@workspace/ui/components/button"
import {
  Card,
  CardContent,
  CardFooter,
  CardHeader,
  CardTitle,
} from "@workspace/ui/components/card"
import type { Product } from "@/types/api"
import { useQueryClient } from "@tanstack/react-query"

import { fetchCart } from "@/api/cart"
import { useAuthStore } from "@/stores/auth-store"
import { useCartStore } from "@/stores/cart-store"
import { useWishlistStore } from "@/stores/wishlist-store"
import { buildCartSyncPayload, useSyncCart } from "@/hooks/use-server-cart"
import { notify } from "@/lib/notify"

type Props = {
  product: Product
}

export function ProductCard({ product }: Props) {
  const navigate = useNavigate()
  const user = useAuthStore((s) => s.user)
  const isStaff = useAuthStore((s) => s.isStaff)
  const qc = useQueryClient()
  const addItem = useCartStore((s) => s.addItem)
  const syncCart = useSyncCart()
  const { toggle, has } = useWishlistStore()
  const saved = has(product.id)

  async function handleAddToCart() {
    if (product.stock <= 0) {
      notify.error("Out of stock", `${product.name} is currently unavailable.`)
      return
    }

    if (!user) {
      addItem(product, 1)
      notify.addedToCart(product.name)
      navigate("/login", { state: { from: "/" } })
      return
    }

    if (isStaff()) return

    notify.addedToCart(product.name)

    try {
      const serverItems = await qc.ensureQueryData({
        queryKey: ["cart"],
        queryFn: fetchCart,
      })
      await syncCart.mutateAsync(
        buildCartSyncPayload(serverItems, product.id),
      )
    } catch (err) {
      notify.error(
        "Could not save cart",
        err instanceof Error ? err.message : undefined,
      )
    }
  }

  return (
    <Card className="flex h-full flex-col">
      <CardHeader className="pb-2">
        <div className="flex items-start justify-between gap-2">
          <CardTitle className="line-clamp-2 text-base">
            {product.name}
          </CardTitle>
          <Button
            variant="ghost"
            size="icon-sm"
            aria-label={saved ? "Remove from wishlist" : "Save product"}
            onClick={() => toggle(product)}
          >
            <Heart className={saved ? "fill-current text-red-500" : ""} />
          </Button>
        </div>
        {product.category_slug && (
          <Badge variant="secondary">{product.category_slug}</Badge>
        )}
      </CardHeader>
      <CardContent className="flex-1 text-sm text-muted-foreground">
        <p className="line-clamp-3">
          {product.description ?? "No description."}
        </p>
        <p className="mt-3 text-lg font-semibold text-foreground">
          ₱{product.price}
        </p>
        <p className="text-muted-foreground mt-1 text-xs">
          {product.stock > 0
            ? `${product.stock} remaining`
            : "Out of stock"}
        </p>
      </CardContent>
      <CardFooter>
        <Button
          className="w-full"
          onClick={handleAddToCart}
          disabled={product.stock <= 0}
        >
          <ShoppingCart />
          {product.stock <= 0 ? "Out of stock" : "Add to cart"}
        </Button>
      </CardFooter>
    </Card>
  )
}
