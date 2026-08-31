import { Navigate } from "react-router-dom"

import { usePermissions } from "@/hooks/use-permissions"

export function AdminIndexRedirect() {
  const { can } = usePermissions()

  if (can("products", "read")) {
    return <Navigate to="/admin/dashboard" replace />
  }
  if (can("categories", "read")) {
    return <Navigate to="/admin/categories" replace />
  }
  if (can("user_prestige", "read")) {
    return <Navigate to="/admin/prestige" replace />
  }
  if (can("payments", "read")) {
    return <Navigate to="/admin/payments" replace />
  }

  return <Navigate to="/" replace />
}