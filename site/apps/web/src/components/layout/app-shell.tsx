import { Link, Navigate, Outlet, useNavigate } from "react-router-dom"
import { ShoppingCart, Store } from "lucide-react"

import { Button } from "@workspace/ui/components/button"
import { Badge } from "@workspace/ui/components/badge"
import { useCartStore } from "@/stores/cart-store"
import { useAuthStore } from "@/stores/auth-store"
import { notify } from "@/lib/notify"

export function AppShell() {
  const cartCount = useCartStore((s) => s.totalItems())
  const user = useAuthStore((s) => s.user)
  const hasAdminAccess = useAuthStore((s) => s.hasAdminAccess)
  const isStaff = useAuthStore((s) => s.isStaff)
  const clearSession = useAuthStore((s) => s.clearSession)

  const navigate = useNavigate()

  function handleLogout() {
    notify.loggedOut()
    clearSession()
    navigate("/login", { replace: true })
  }

  // Staff belong in /admin — guard even if they reach AppShell directly
  if (user && isStaff()) {
    return <Navigate to="/admin/dashboard" replace />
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
                {hasAdminAccess() && (
                  <Button
                    variant="ghost"
                    render={<Link to="/admin" />}
                    nativeButton={false}
                  >
                    Admin
                  </Button>
                )}
                {user && !isStaff() && (
                  <Button
                    variant="outline"
                    className="gap-2"
                    render={<Link to="/cart" />}
                    nativeButton={false}
                  >
                    <ShoppingCart className="size-4" />
                    {cartCount > 0 && <Badge>{cartCount}</Badge>}
                  </Button>
                )}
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
