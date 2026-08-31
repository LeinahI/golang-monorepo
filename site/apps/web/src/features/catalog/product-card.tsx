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
import { useAuthStore } from "@/stores/auth-store"
import { useCartStore } from "@/stores/cart-store"
import { useWishlistStore } from "@/stores/wishlist-store"

type Props = {
  product: Product
}

export function ProductCard({ product }: Props) {
  const navigate = useNavigate()
  const user = useAuthStore((s) => s.user)
  const addItem = useCartStore((s) => s.addItem)
  const { toggle, has } = useWishlistStore()
  const saved = has(product.id)

  function handleAddToCart() {
    addItem(product, 1)
    if (!user) {
      navigate("/login", { state: { from: "/" } })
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
      </CardContent>
      <CardFooter>
        <Button className="w-full" onClick={handleAddToCart}>
          <ShoppingCart />
          Add to cart
        </Button>
      </CardFooter>
    </Card>
  )
}