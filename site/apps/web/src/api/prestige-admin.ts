import { apiClient, unwrap } from "@/api/client"
import type { ApiEnvelope, PrestigePassRow } from "@/types/api"

export function fetchPrestigePasses() {
  return unwrap(
    apiClient.get<ApiEnvelope<PrestigePassRow[]>>("/api/v1/admin/prestige"),
  )
}