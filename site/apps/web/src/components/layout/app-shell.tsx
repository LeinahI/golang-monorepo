import { Link, Outlet } from "react-router-dom"
import { ShoppingCart, Store } from "lucide-react"

import { Button } from "@workspace/ui/components/button"
import { Badge } from "@workspace/ui/components/badge"
import { useCartStore } from "@/stores/cart-store"

export function AppShell() {
  const cartCount = useCartStore((s) => s.totalItems())

  return (
    <div className="min-h-svh bg-background">
      <header className="border-b">
        <div className="mx-auto flex h-14 max-w-6xl items-center justify-between px-4">
          <Link to="/" className="flex items-center gap-2 font-semibold">
            <Store className="size-5" />
            Ecommerce
          </Link>
          <nav className="flex items-center gap-2">
            <Button variant="ghost" asChild>
              <Link to="/">Shop</Link>
            </Button>
            {/* Step 08: /cart, Step 06: /login, Step 07: /admin */}
            <Button variant="outline" asChild>
              <Link to="/cart" className="gap-2">
                <ShoppingCart className="size-4" />
                {cartCount > 0 && <Badge>{cartCount}</Badge>}
              </Link>
            </Button>
          </nav>
        </div>
      </header>
      <main className="mx-auto max-w-6xl px-4 py-6">
        <Outlet />
      </main>
    </div>
  )
}