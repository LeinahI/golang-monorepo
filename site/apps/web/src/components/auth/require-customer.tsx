import { Navigate, Outlet } from "react-router-dom"

import { useAuthStore } from "@/stores/auth-store"

/** Blocks staff from shop/cart/checkout — they belong in /admin. */
export function RequireCustomer() {
  const isStaff = useAuthStore((s) => s.isStaff)

  if (isStaff()) {
    return <Navigate to="/admin/dashboard" replace />
  }

  return <Outlet />
}