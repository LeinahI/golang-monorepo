import { Navigate, Outlet } from "react-router-dom"

import { usePermissions } from "@/hooks/use-permissions"
import type { AdminResource, PermissionAction } from "@/types/api"

type Props = {
  resource: AdminResource
  action?: PermissionAction
}

export function RequirePermission({ resource, action = "read" }: Props) {
  const { can } = usePermissions()

  if (!can(resource, action)) {
    return <Navigate to="/" replace />
  }

  return <Outlet />
}