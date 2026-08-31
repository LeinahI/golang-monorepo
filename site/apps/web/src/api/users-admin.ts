import { apiClient, unwrap } from "@/api/client"
import type {
  AdminUser,
  ApiEnvelope,
  CreateAdminUserInput,
  UpdateAdminUserInput,
} from "@/types/api"

export function fetchAdminUsers() {
  return unwrap(
    apiClient.get<ApiEnvelope<AdminUser[]>>("/api/v1/admin/users"),
  )
}

export function createAdminUser(input: CreateAdminUserInput) {
  return unwrap(
    apiClient.post<ApiEnvelope<AdminUser>>("/api/v1/admin/users", input),
  )
}

export function updateAdminUser(id: string, input: UpdateAdminUserInput) {
  return unwrap(
    apiClient.patch<ApiEnvelope<AdminUser>>(`/api/v1/admin/users/${id}`, input),
  )
}

export function deleteAdminUser(id: string) {
  return unwrap(
    apiClient.delete<ApiEnvelope<null>>(`/api/v1/admin/users/${id}`),
  )
}