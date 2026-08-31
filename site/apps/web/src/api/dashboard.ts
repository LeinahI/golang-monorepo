import { apiClient, unwrap } from "@/api/client"
import type { ApiEnvelope, DashboardStats } from "@/types/api"

export function fetchDashboardStats() {
  return unwrap(
    apiClient.get<ApiEnvelope<DashboardStats>>("/api/v1/admin/dashboard"),
  )
}