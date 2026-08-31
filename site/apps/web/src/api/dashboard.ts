import { apiClient, unwrap } from "@/api/client"
import type { ApiEnvelope, DashboardCharts, DashboardStats } from "@/types/api"

export function fetchDashboardStats() {
  return unwrap(
    apiClient.get<ApiEnvelope<DashboardStats>>("/api/v1/admin/dashboard"),
  )
}

export function fetchDashboardCharts() {
  return unwrap(
    apiClient.get<ApiEnvelope<DashboardCharts>>("/api/v1/admin/dashboard/charts"),
  )
}
