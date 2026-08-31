import { Navigate, Outlet } from "react-router-dom"

import type { UserRole } from "@/types/api"
import { useAuthStore } from "@/stores/auth-store"

type Props = {
  roles: UserRole[]
}

export function RequireRole({ roles }: Props) {
  const hasRole = useAuthStore((s) => s.hasRole(...roles))

  if (!hasRole) {
    return <Navigate to="/" replace />
  }

  return <Outlet />
}