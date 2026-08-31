import { Link, Outlet, useNavigate } from "react-router-dom"
import { ShoppingCart, Store } from "lucide-react"

import { Button } from "@workspace/ui/components/button"
import { Badge } from "@workspace/ui/components/badge"
import { useCartStore } from "@/stores/cart-store"
import { useAuthStore } from "@/stores/auth-store"

export function AppShell() {
  const cartCount = useCartStore((s) => s.totalItems())
  const user = useAuthStore((s) => s.user)
  const can = useAuthStore((s) => s.can)
  const clearSession = useAuthStore((s) => s.clearSession)

  const hasAdminAccess =
    can("products", "read") ||
    can("categories", "read") ||
    can("user_prestige", "read") ||
    can("payments", "read")

  const navigate = useNavigate()

  function handleLogout() {
    clearSession()
    navigate("/login", { replace: true })
  }

  return (
    <div className="min-h-svh bg-background">
      <header className="border-b">
        <div className="mx-auto flex h-14 max-w-6xl items-center justify-between px-4">
          <Link to="/" className="flex items-center gap-2 font-semibold">
            <Store className="size-5" />
            Ecommerce
          </Link>
          <nav className="flex items-center gap-2">
            {user ? (
              <>
                {hasAdminAccess && (
                  <Button
                    variant="ghost"
                    render={<Link to="/admin" />}
                    nativeButton={false}
                  >
                    Admin
                  </Button>
                )}
                <Button
                  variant="outline"
                  className="gap-2"
                  render={<Link to="/cart" />}
                  nativeButton={false}
                >
                  <ShoppingCart className="size-4" />
                  {cartCount > 0 && <Badge>{cartCount}</Badge>}
                </Button>
                <span className="text-sm text-muted-foreground">
                  {user.name} ({user.roles.join(", ")})
                </span>
                <Button variant="ghost" onClick={handleLogout}>
                  Logout
                </Button>
              </>
            ) : (
              <Button
                variant="ghost"
                render={<Link to="/login" />}
                nativeButton={false}
              >
                Login
              </Button>
            )}
          </nav>
        </div>
      </header>
      <main className="mx-auto max-w-6xl px-4 py-6">
        <Outlet />
      </main>
    </div>
  )
}
