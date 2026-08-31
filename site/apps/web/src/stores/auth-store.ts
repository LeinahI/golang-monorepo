/* Wire apiClient interceptors to attach Authorization: Bearer ${token} in Step 06. */
import { create } from "zustand"

import type { UserRole } from "@/types/api"

type AuthUser = {
  id: string
  name: string
  email: string
  role: UserRole
}

type AuthState = {
  user: AuthUser | null
  token: string | null
  setSession: (user: AuthUser, token: string) => void
  clearSession: () => void
  hasRole: (...roles: UserRole[]) => boolean
}

export const useAuthStore = create<AuthState>((set, get) => ({
  user: null,
  token: null,
  setSession: (user, token) => set({ user, token }),
  clearSession: () => set({ user: null, token: null }),
  hasRole: (...roles) => {
    const user = get().user
    return user ? roles.includes(user.role) : false
  },
}))
