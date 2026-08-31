import { apiClient, unwrap } from "@/api/client"
import type {
  ApiEnvelope,
  DashboardCharts,
  DashboardStats,
  PrestigeTrendPoint,
} from "@/types/api"

export type PrestigePeriod = "weekly" | "monthly"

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

export function fetchPrestigeTrend(period: PrestigePeriod = "weekly") {
  return unwrap(
    apiClient.get<ApiEnvelope<PrestigeTrendPoint[]>>(
      "/api/v1/admin/dashboard/prestige-trend",
      { params: { period } },
    ),
  )
}
