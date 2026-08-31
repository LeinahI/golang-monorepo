import { Link, useNavigate } from "react-router-dom"
import { Minus, Plus, Trash2 } from "lucide-react"

import { Button } from "@workspace/ui/components/button"
import { Card, CardContent } from "@workspace/ui/components/card"
import { Skeleton } from "@workspace/ui/components/skeleton"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@workspace/ui/components/table"
import { useSyncCart, useServerCart } from "@/hooks/use-server-cart"
import { useAuthStore } from "@/stores/auth-store"

export function CartPage() {
  const navigate = useNavigate()
  const user = useAuthStore((s) => s.user)
  const { data: items = [], isLoading, error } = useServerCart()
  const syncCart = useSyncCart()

  const subtotal = items.reduce(
    (sum, i) => sum + parseFloat(i.price) * i.quantity,
    0,
  )
  const hasPrestige = user?.prestige?.active ?? false
  const discountEligible = hasPrestige && subtotal >= 800
  const estimatedDiscount = discountEligible ? subtotal * 0.3 : 0
  const estimatedTotal = subtotal - estimatedDiscount

  function updateQty(productId: string, quantity: number) {
    const next = items
      .map((i) =>
        i.product_id === productId ? { ...i, quantity } : i,
      )
      .filter((i) => i.quantity > 0)
      .map((i) => ({ product_id: i.product_id, quantity: i.quantity }))
    syncCart.mutate(next)
  }

  if (isLoading) {
    return <Skeleton className="h-48 w-full" />
  }

  if (error) {
    return (
      <p className="text-destructive text-sm">
        {error instanceof Error ? error.message : "Failed to load cart"}
      </p>
    )
  }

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

      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>Product</TableHead>
            <TableHead>Price</TableHead>
            <TableHead>Remaining</TableHead>
            <TableHead className="w-[140px]">Qty</TableHead>
            <TableHead className="text-right">Line total</TableHead>
            <TableHead className="w-[60px]" />
          </TableRow>
        </TableHeader>
        <TableBody>
          {items.map((item) => (
            <TableRow key={item.product_id}>
              <TableCell className="font-medium">{item.product_name}</TableCell>
              <TableCell>₱{item.price}</TableCell>
              <TableCell>{item.stock}</TableCell>
              <TableCell>
                <div className="flex items-center gap-1">
                  <Button
                    variant="outline"
                    size="icon-sm"
                    onClick={() => updateQty(item.product_id, item.quantity - 1)}
                  >
                    <Minus className="size-4" />
                  </Button>
                  <span className="w-6 text-center">{item.quantity}</span>
                  <Button
                    variant="outline"
                    size="icon-sm"
                    disabled={item.quantity >= item.stock}
                    onClick={() => updateQty(item.product_id, item.quantity + 1)}
                  >
                    <Plus className="size-4" />
                  </Button>
                </div>
              </TableCell>
              <TableCell className="text-right">
                ₱{(parseFloat(item.price) * item.quantity).toFixed(2)}
              </TableCell>
              <TableCell>
                <Button
                  variant="ghost"
                  size="icon-sm"
                  onClick={() => updateQty(item.product_id, 0)}
                >
                  <Trash2 className="size-4" />
                </Button>
              </TableCell>
            </TableRow>
          ))}
        </TableBody>
      </Table>

      <Card>
        <CardContent className="space-y-2 pt-6">
          <div className="flex justify-between text-sm">
            <span>Subtotal</span>
            <span>₱{subtotal.toFixed(2)}</span>
          </div>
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
          <Button className="w-full" onClick={() => navigate("/checkout")}>
            Proceed to checkout
          </Button>
        </CardContent>
      </Card>
    </div>
  )
}