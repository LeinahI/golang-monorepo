import { useState } from "react"
import { useNavigate } from "react-router-dom"
import { QRCodeSVG } from "qrcode.react"
import { useQueryClient } from "@tanstack/react-query"

import { Button } from "@workspace/ui/components/button"
import { Card, CardContent, CardHeader, CardTitle } from "@workspace/ui/components/card"
import { Skeleton } from "@workspace/ui/components/skeleton"
import { createOrder } from "@/api/orders"
import { useServerCart } from "@/hooks/use-server-cart"

export function CheckoutPage() {
  const navigate = useNavigate()
  const qc = useQueryClient()
  const { data: items = [], isLoading, error: loadError } = useServerCart()

  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [result, setResult] = useState<Awaited<ReturnType<typeof createOrder>> | null>(null)

  const itemCount = items.reduce((sum, i) => sum + i.quantity, 0)

  async function handleCheckout() {
    if (items.length === 0) return
    setLoading(true)
    setError(null)
    try {
      const order = await createOrder({
        items: items.map((i) => ({
          product_id: i.product_id,
          quantity: i.quantity,
        })),
      })
      await qc.invalidateQueries({ queryKey: ["cart"] })
      setResult(order)
    } catch (err) {
      setError(err instanceof Error ? err.message : "Checkout failed")
    } finally {
      setLoading(false)
    }
  }

  if (isLoading) {
    return <Skeleton className="mx-auto h-48 max-w-md w-full" />
  }

  if (loadError) {
    return (
      <p className="text-destructive text-sm">
        {loadError instanceof Error ? loadError.message : "Failed to load cart"}
      </p>
    )
  }

  if (result) {
    return (
      <div className="mx-auto max-w-md space-y-6 text-center">
        <h1 className="text-2xl font-semibold">Take this to the counter</h1>
        <p className="text-muted-foreground text-sm">
          Screenshot or photograph this screen. Pay at the counter — the cashier
          will scan the QR code or enter your order number below if scanning
          fails.
        </p>
        <Card>
          <CardHeader>
            <CardTitle className="font-mono text-base">{result.order_number}</CardTitle>
            <p className="text-muted-foreground text-xs">
              Order number (backup if QR does not scan)
            </p>
          </CardHeader>
          <CardContent className="flex flex-col items-center gap-4">
            <QRCodeSVG value={result.qr_payload} size={200} />
            <div className="w-full space-y-1 text-sm">
              <div className="flex justify-between">
                <span>Subtotal</span>
                <span>₱{result.subtotal}</span>
              </div>
              {parseFloat(result.discount_amount) > 0 && (
                <div className="flex justify-between text-green-600">
                  <span>Prestige discount</span>
                  <span>-₱{result.discount_amount}</span>
                </div>
              )}
              <div className="flex justify-between font-semibold">
                <span>Pay at counter</span>
                <span>₱{result.total}</span>
              </div>
              <p className="text-muted-foreground text-xs">
                Status: {result.status} — awaiting payment
              </p>
            </div>
          </CardContent>
        </Card>
        <Button onClick={() => navigate("/")}>Back to shop</Button>
      </div>
    )
  }

  return (
    <div className="mx-auto max-w-md space-y-4">
      <h1 className="text-2xl font-semibold">Confirm checkout</h1>
      <p className="text-muted-foreground text-sm">
        {itemCount} item(s). You will receive a QR code and order number to
        pay at the counter — no online payment.
      </p>
      {error && <p className="text-destructive text-sm">{error}</p>}
      <Button
        className="w-full"
        disabled={loading || itemCount === 0}
        onClick={handleCheckout}
      >
        {loading ? "Placing order…" : "Place order"}
      </Button>
      <Button variant="outline" className="w-full" onClick={() => navigate("/cart")}>
        Back to cart
      </Button>
    </div>
  )
}