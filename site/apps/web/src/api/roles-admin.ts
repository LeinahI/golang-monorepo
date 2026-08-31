import { apiClient, unwrap } from "@/api/client"
import type { ApiEnvelope, RoleWithPermissions } from "@/types/api"

export function fetchRoles() {
  return unwrap(
    apiClient.get<ApiEnvelope<RoleWithPermissions[]>>("/api/v1/admin/roles"),
  )
}

export function updateRolePermissions(slug: string, permissionKeys: string[]) {
  return unwrap(
    apiClient.put<ApiEnvelope<RoleWithPermissions>>(
      `/api/v1/admin/roles/${slug}/permissions`,
      { permission_keys: permissionKeys },
    ),
  )
}