import { create } from "zustand"
import { persist } from "zustand/middleware"

import type { AdminResource, PermissionAction, PublicUser } from "@/types/api"

type AuthState = {
  user: PublicUser | null
  token: string | null
  setSession: (user: PublicUser, token: string) => void
  clearSession: () => void
  can: (resource: AdminResource, action: PermissionAction) => boolean
  hasAdminAccess: () => boolean
}

export const useAuthStore = create<AuthState>()(
  persist(
    (set, get) => ({
      user: null,
      token: null,
      setSession: (user, token) => set({ user, token }),
      clearSession: () => set({ user: null, token: null }),
      can: (resource, action) => {
        const user = get().user
        if (!user) return false
        if (user.roles.includes("super_admin")) return true
        return user.permissions.some(
          (p) => p.resource === resource && p.action === action
        )
      },
      hasAdminAccess: () => {
        const { can } = get()
        return (
          can("products", "read") ||
          can("categories", "read") ||
          can("user_prestige", "read") ||
          can("payments", "read")
        )
      },
    }),
    { name: "auth-storage" }
  )
)
