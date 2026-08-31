import { Navigate } from "react-router-dom"

import { useAuthStore } from "@/stores/auth-store"

export function AdminIndexRedirect() {
  const hasAdminAccess = useAuthStore((s) => s.hasAdminAccess)

  if (hasAdminAccess()) {
    return <Navigate to="/admin/dashboard" replace />
  }

  return <Navigate to="/" replace />
}
