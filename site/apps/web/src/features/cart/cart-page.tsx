import { Link, useNavigate } from "react-router-dom"
import { Minus, Plus, Trash2 } from "lucide-react"

import { Button } from "@workspace/ui/components/button"
import { Card, CardContent, CardHeader, CardTitle } from "@workspace/ui/components/card"
import { useAuthStore } from "@/stores/auth-store"
import { useCartStore } from "@/stores/cart-store"

export function CartPage() {
  const navigate = useNavigate()
  const user = useAuthStore((s) => s.user)
  const items = useCartStore((s) => s.items)
  const updateQuantity = useCartStore((s) => s.updateQuantity)
  const removeItem = useCartStore((s) => s.removeItem)
  const subtotal = useCartStore((s) => s.subtotal())

  const hasPrestige = user?.prestige.active ?? false
  const discountEligible = hasPrestige && subtotal >= 800
  const estimatedDiscount = discountEligible ? subtotal * 0.3 : 0
  const estimatedTotal = subtotal - estimatedDiscount

  if (items.length === 0) {
    return (
      <div className="space-y-4 text-center">
        <h1 className="text-2xl font-semibold">Your cart</h1>
        <p className="text-muted-foreground text-sm">Your cart is empty.</p>
        <Button render={<Link to="/" />} nativeButton={false}>
          Continue shopping
        </Button>
      </div>
    )
  }

  return (
    <div className="space-y-6">
      <h1 className="text-2xl font-semibold">Your cart</h1>

      <div className="grid gap-4">
        {items.map(({ product, quantity }) => (
          <Card key={product.id}>
            <CardHeader className="pb-2">
              <CardTitle className="text-base">{product.name}</CardTitle>
            </CardHeader>
            <CardContent className="flex flex-wrap items-center justify-between gap-4">
              <p className="font-semibold">₱{product.price}</p>
              <div className="flex items-center gap-2">
                <Button
                  variant="outline"
                  size="icon-sm"
                  onClick={() => updateQuantity(product.id, quantity - 1)}
                >
                  <Minus className="size-4" />
                </Button>
                <span className="w-8 text-center">{quantity}</span>
                <Button
                  variant="outline"
                  size="icon-sm"
                  onClick={() => updateQuantity(product.id, quantity + 1)}
                >
                  <Plus className="size-4" />
                </Button>
                <Button
                  variant="ghost"
                  size="icon-sm"
                  onClick={() => removeItem(product.id)}
                >
                  <Trash2 className="size-4" />
                </Button>
              </div>
            </CardContent>
          </Card>
        ))}
      </div>

      <Card>
        <CardContent className="space-y-2 pt-6">
          <div className="flex justify-between text-sm">
            <span>Subtotal</span>
            <span>₱{subtotal.toFixed(2)}</span>
          </div>
          {hasPrestige ? (
            <p className="text-muted-foreground text-xs">
              Prestige active — 30% off applies at checkout when subtotal ≥ ₱800
            </p>
          ) : (
            <p className="text-muted-foreground text-xs">
              Spend ₱1,000+ on a paid order to earn Prestige (discount starts on
              your next purchase)
            </p>
          )}
          {discountEligible && (
            <div className="flex justify-between text-sm text-green-600">
              <span>Est. prestige discount (30%)</span>
              <span>-₱{estimatedDiscount.toFixed(2)}</span>
            </div>
          )}
          <div className="flex justify-between font-semibold">
            <span>Est. total</span>
            <span>₱{estimatedTotal.toFixed(2)}</span>
          </div>
          <p className="text-muted-foreground text-xs">
            Final totals are calculated by the server at checkout.
          </p>
          <Button className="w-full" onClick={() => navigate("/checkout")}>
            Proceed to checkout
          </Button>
        </CardContent>
      </Card>
    </div>
  )
}