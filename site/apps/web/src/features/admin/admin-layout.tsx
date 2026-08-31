import { NavLink, Outlet, useNavigate } from "react-router-dom"

import { Button } from "@workspace/ui/components/button"
import { usePermissions } from "@/hooks/use-permissions"
import { useAuthStore } from "@/stores/auth-store"
import { notify } from "@/lib/notify"
import type { AdminResource } from "@/types/api"

const navItems: {
  to: string
  label: string
  resource?: AdminResource
}[] = [
  { to: "/admin/dashboard", label: "Dashboard" },
  { to: "/admin/products", label: "Products", resource: "products" },
  { to: "/admin/categories", label: "Categories", resource: "categories" },
  { to: "/admin/prestige", label: "User Prestige", resource: "user_prestige" },
  { to: "/admin/payments", label: "Payments", resource: "payments" },
  { to: "/admin/roles", label: "Roles", resource: "roles" },
  { to: "/admin/users", label: "Users", resource: "users" },
]

export function AdminLayout() {
  const { can } = usePermissions()
  const hasAdminAccess = useAuthStore((s) => s.hasAdminAccess)
  const clearSession = useAuthStore((s) => s.clearSession)
  const navigate = useNavigate()
  const visible = navItems.filter(
    (item) => !item.resource || can(item.resource, "read"),
  )

  function handleLogout() {
    notify.loggedOut()
    clearSession()
    navigate("/login", { replace: true })
  }

  if (!hasAdminAccess()) {
    return (
      <div className="mx-auto max-w-lg space-y-4 py-12 text-center">
        <h1 className="text-xl font-semibold">No admin access</h1>
        <p className="text-sm text-muted-foreground">
          Your account has no admin permissions.
        </p>
        <Button onClick={handleLogout}>Logout</Button>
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
            <Button variant="outline" size="sm" onClick={handleLogout}>
              Logout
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
