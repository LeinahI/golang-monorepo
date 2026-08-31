import { Link, NavLink, Outlet } from "react-router-dom"

import { Button } from "@workspace/ui/components/button"
import { usePermissions } from "@/hooks/use-permissions"
import type { AdminResource } from "@/types/api"

const navItems: {
  to: string
  label: string
  resource: AdminResource
}[] = [
  { to: "/admin/dashboard", label: "Dashboard", resource: "products" },
  { to: "/admin/products", label: "Products", resource: "products" },
  { to: "/admin/categories", label: "Categories", resource: "categories" },
  { to: "/admin/prestige", label: "User Prestige", resource: "user_prestige" },
  { to: "/admin/payments", label: "Payments", resource: "payments" },
]

export function AdminLayout() {
  const { can } = usePermissions()
  const visible = navItems.filter((item) => can(item.resource, "read"))

  if (visible.length === 0) {
    return (
      <div className="mx-auto max-w-lg space-y-4 py-12 text-center">
        <h1 className="text-xl font-semibold">No admin access</h1>
        <p className="text-muted-foreground text-sm">
          Your account has no admin permissions.
        </p>
        <Button render={<Link to="/" />} nativeButton={false}>
          Back to shop
        </Button>
      </div>
    )
  }

  return (
    <div className="min-h-svh bg-background">
      <header className="border-b">
        <div className="mx-auto flex h-14 max-w-6xl items-center justify-between px-4">
          <span className="font-semibold">Admin</span>
          <nav className="flex items-center gap-1">
            {visible.map((item) => (
              <Button
                key={item.to}
                variant="ghost"
                size="sm"
                render={<NavLink to={item.to} />}
                nativeButton={false}
              >
                {item.label}
              </Button>
            ))}
            <Button
              variant="outline"
              size="sm"
              render={<Link to="/" />}
              nativeButton={false}
            >
              Shop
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