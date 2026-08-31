import { apiClient, unwrap } from "@/api/client"
import type {
  ApiEnvelope,
  CreateRoleInput,
  RoleWithPermissions,
  UpdateRoleInput,
} from "@/types/api"

export function fetchRoles() {
  return unwrap(
    apiClient.get<ApiEnvelope<RoleWithPermissions[]>>("/api/v1/admin/roles"),
  )
}

export function createRole(input: CreateRoleInput) {
  return unwrap(
    apiClient.post<ApiEnvelope<RoleWithPermissions>>("/api/v1/admin/roles", input),
  )
}

export function updateRole(slug: string, input: UpdateRoleInput) {
  return unwrap(
    apiClient.patch<ApiEnvelope<RoleWithPermissions>>(
      `/api/v1/admin/roles/${slug}`,
      input,
    ),
  )
}

export function deleteRole(slug: string) {
  return unwrap(
    apiClient.delete<ApiEnvelope<null>>(`/api/v1/admin/roles/${slug}`),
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