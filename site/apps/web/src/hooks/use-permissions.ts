import { useAuthStore } from "@/stores/auth-store"

export function usePermissions() {
  const can = useAuthStore((s) => s.can)
  return { can }
}