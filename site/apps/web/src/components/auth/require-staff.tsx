import { Navigate, Outlet } from "react-router-dom"

import { useAuthStore } from "@/stores/auth-store"

export function RequireStaff() {
  const hasAdminAccess = useAuthStore((s) => s.hasAdminAccess)

  if (!hasAdminAccess()) {
    return <Navigate to="/" replace />
  }

  return <Outlet />
}