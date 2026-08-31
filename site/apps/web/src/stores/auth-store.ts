import { create } from "zustand"
import { persist } from "zustand/middleware"

import type { AdminResource, PermissionAction, PublicUser } from "@/types/api"

/** Any admin-panel read permission means the user is staff, not a shop customer. */
const STAFF_RESOURCES: AdminResource[] = [
  "products",
  "categories",
  "user_prestige",
  "payments",
  "roles",
  "users",
]

type AuthState = {
  user: PublicUser | null
  token: string | null
  setSession: (user: PublicUser, token: string) => void
  clearSession: () => void
  can: (resource: AdminResource, action: PermissionAction) => boolean
  hasAdminAccess: () => boolean,
  isStaff: () => boolean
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
        // Match backend: super_admin bypasses permission checks
        if (user.roles.includes("super_admin")) return true
        return user.permissions.some(
          (p) => p.resource === resource && p.action === action
        )
      },
      hasAdminAccess: () => {
        const { can } = get()
        return STAFF_RESOURCES.some((resource) => can(resource, "read"))
      },
      isStaff: () => get().hasAdminAccess(),
    }),
    { name: "auth-storage" }
  )
)
