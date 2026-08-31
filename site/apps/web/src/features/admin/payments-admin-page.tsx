import { useCallback, useEffect, useState } from "react"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { Html5QrcodeScanner } from "html5-qrcode"

import { Button } from "@workspace/ui/components/button"
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@workspace/ui/components/card"
import { Input } from "@workspace/ui/components/input"
import { Label } from "@workspace/ui/components/label"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@workspace/ui/components/table"
import {
  cancelOrder,
  confirmOrderPayment,
  fetchAdminOrders,
} from "@/api/orders"
import { usePermissions } from "@/hooks/use-permissions"

type OrderFilter = "pending" | "paid" | "cancelled"

const ORDER_FILTERS: { value: OrderFilter; label: string }[] = [
  { value: "pending", label: "Pending Orders" },
  { value: "paid", label: "Completed Orders" },
  { value: "cancelled", label: "Cancelled Orders" },
]

function resolveOrderNumber(raw: string): string {
  try {
    const parsed = JSON.parse(raw) as { order_number?: string }
    if (parsed.order_number) return parsed.order_number
  } catch {
    /* plain order number */
  }
  return raw.trim()
}

export function PaymentsAdminPage() {
  const { can } = usePermissions()
  const qc = useQueryClient()
  const [manualNumber, setManualNumber] = useState("")
  const [scanResult, setScanResult] = useState<string | null>(null)
  const [orderFilter, setOrderFilter] = useState<OrderFilter>("pending")

  const { data: orders = [], isLoading } = useQuery({
    queryKey: ["admin", "orders", orderFilter],
    queryFn: () => fetchAdminOrders(orderFilter),
  })

  const payMutation = useMutation({
    mutationFn: confirmOrderPayment,
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["admin", "orders"] })
      qc.invalidateQueries({ queryKey: ["admin", "dashboard"] })
      setManualNumber("")
      setScanResult(null)
    },
  })

  const cancelMutation = useMutation({
    mutationFn: cancelOrder,
    onSuccess: () => qc.invalidateQueries({ queryKey: ["admin", "orders"] }),
  })

  const handleScan = useCallback((decoded: string) => {
    setScanResult(decoded)
    setManualNumber(resolveOrderNumber(decoded))
  }, [])

  useEffect(() => {
    const scanner = new Html5QrcodeScanner(
      "qr-reader",
      { fps: 10, qrbox: { width: 250, height: 250 } },
      false,
    )
    scanner.render(handleScan, () => {})
    return () => {
      scanner.clear().catch(() => {})
    }
  }, [handleScan])

  const activeOrderNumber = manualNumber.trim()

  return (
    <div className="space-y-6">
      <h1 className="text-2xl font-semibold">Counter — Confirm payment</h1>
      <p className="text-sm text-muted-foreground">
        Scan the customer&apos;s QR (from their phone screenshot) or type the
        order number if scanning fails.
      </p>

      <div className="grid gap-6 lg:grid-cols-2">
        <Card>
          <CardHeader>
            <CardTitle className="text-base">Scan QR</CardTitle>
          </CardHeader>
          <CardContent>
            <div id="qr-reader" className="w-full" />
            {scanResult && (
              <p className="mt-2 text-xs break-all text-muted-foreground">
                Scanned: {scanResult}
              </p>
            )}
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle className="text-base">Manual entry</CardTitle>
          </CardHeader>
          <CardContent className="space-y-4">
            <div className="space-y-2">
              <Label htmlFor="order-number">Order number</Label>
              <Input
                id="order-number"
                placeholder="ORD-20260831-AB12CD34"
                value={manualNumber}
                onChange={(e) => setManualNumber(e.target.value)}
              />
            </div>
            {can("payments", "update") && (
              <div className="flex gap-2">
                <Button
                  disabled={!activeOrderNumber || payMutation.isPending}
                  onClick={() => payMutation.mutate(activeOrderNumber)}
                >
                  Confirm payment
                </Button>
                <Button
                  variant="destructive"
                  disabled={!activeOrderNumber || cancelMutation.isPending}
                  onClick={() => cancelMutation.mutate(activeOrderNumber)}
                >
                  Cancel order
                </Button>
              </div>
            )}
          </CardContent>
        </Card>
      </div>

      <div>
        <div className="mb-4 flex flex-wrap gap-2">
          {ORDER_FILTERS.map(({ value, label }) => (
            <Button
              key={value}
              variant={orderFilter === value ? "default" : "outline"}
              onClick={() => setOrderFilter(value)}
            >
              {label}
            </Button>
          ))}
        </div>
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Order #</TableHead>
              <TableHead>Customer</TableHead>
              <TableHead>Original price</TableHead>
              <TableHead>Total</TableHead>
              <TableHead>Created</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {isLoading ? (
              <TableRow>
                <TableCell colSpan={5} className="text-muted-foreground">
                  Loading…
                </TableCell>
              </TableRow>
            ) : orders.length === 0 ? (
              <TableRow>
                <TableCell colSpan={5} className="text-muted-foreground">
                  No orders in this list.
                </TableCell>
              </TableRow>
            ) : (
              orders.map((o) => (
                <TableRow key={o.order_number}>
                  <TableCell className="font-mono text-sm">
                    {o.order_number}
                  </TableCell>
                  <TableCell>{o.customer_email}</TableCell>
                  <TableCell>₱{o.subtotal}</TableCell>
                  <TableCell>₱{o.total}</TableCell>
                  <TableCell>{new Date(o.created_at).toLocaleString()}</TableCell>
                </TableRow>
              ))
            )}
          </TableBody>
        </Table>
      </div>
    </div>
  )
}
