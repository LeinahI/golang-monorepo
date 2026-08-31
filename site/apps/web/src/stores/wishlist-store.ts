import { create } from "zustand"
import { persist } from "zustand/middleware"
import { notify } from "@/lib/notify"
import type { Product } from "@/types/api"

type WishlistState = {
  items: Product[]
  toggle: (product: Product) => void
  has: (productId: string) => boolean
}

export const useWishlistStore = create<WishlistState>()(
  persist(
    (set, get) => ({
      items: [],
      toggle: (product) =>
        set((state) => {
          const exists = state.items.some((p) => p.id === product.id)
          if (exists) {
            notify.removedFromWishlist(product.name)
            return { items: state.items.filter((p) => p.id !== product.id) }
          }
          notify.addedToWishlist(product.name)
          return { items: [...state.items, product] }
        }),
      has: (productId) => get().items.some((p) => p.id === productId),
    }),
    { name: "wishlist-storage" },
  ),
)