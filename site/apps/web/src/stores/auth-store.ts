import { create } from "zustand"
import { persist } from "zustand/middleware"

import type { PublicUser, UserRole } from "@/types/api"

type AuthState = {
  user: PublicUser | null
  token: string | null
  setSession: (user: PublicUser, token: string) => void
  clearSession: () => void
  hasRole: (...roles: UserRole[]) => boolean
}

export const useAuthStore = create<AuthState>()(
  persist(
    (set, get) => ({
      user: null,
      token: null,
      setSession: (user, token) => set({ user, token }),
      clearSession: () => set({ user: null, token: null }),
      hasRole: (...roles) => {
        const user = get().user
        return user ? roles.includes(user.role) : false
      },
    }),
    { name: "auth-storage" }
  )
)
