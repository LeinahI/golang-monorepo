# Step 05 — React Site: API Layer, TanStack Query, Virtual List & Zustand

**Goal:** Wire the existing shadcn/ui + Vite monorepo (`site/`) to the Go API. Build a product catalog page with server state (TanStack Query + Virtual), client state (Zustand), and a folder structure ready for auth, RBAC, and checkout in later steps.

**Time:** ~90–120 minutes  
**Prerequisite:** Step 04 complete (`GET /api/v1/categories`, paginated `GET /api/v1/products`, CORS allows `http://localhost:5173`)

**Already done:** `site/` initialized via `npx shadcn@latest init -t vite` (Turbo monorepo: `apps/web` + `packages/ui`).

---

## Frontend architecture (what we're building)

This is **feature-based React** — not a mirror of the Go layers, but aligned with how `ws/` exposes HTTP:

```
Browser (site/apps/web)
    │
    ├── api/           axios client → unwraps Go JSON envelope
    ├── types/         TypeScript shapes matching ws/internal/domain
    ├── hooks/         TanStack Query hooks (server state)
    ├── stores/        Zustand (cart, wishlist, auth UI — client state)
    ├── features/      screens by domain (catalog, admin, checkout…)
    └── components/    shared layout (header, shell)
         │
         ▼
    ws/ handler → service → repository → PostgreSQL
```

| Concern | Tool | Owns |
|---------|------|------|
| **Server state** | TanStack Query | Products, categories, orders (from API) |
| **Long lists** | TanStack Virtual | Virtualized product grid |
| **Client state** | Zustand | Cart, wishlist, UI prefs, auth session (later) |
| **HTTP** | Axios | Base URL, headers, error mapping |
| **UI** | shadcn/ui | Cards, buttons, forms, dialogs |

> **Not in Step 05:** Login, RBAC guards, admin CRUD forms, checkout QR, cashier flow — those need backend APIs first (Steps 06–09 below).

---

## What you will have when done

```
site/apps/web/src/
├── api/
│   ├── client.ts              # axios instance + envelope unwrap
│   ├── categories.ts
│   └── products.ts
├── types/
│   └── api.ts                   # Product, Category, PaginatedProducts, Envelope
├── lib/
│   └── query-client.ts
├── hooks/
│   ├── query-keys.ts
│   ├── use-categories.ts
│   └── use-products.ts
├── stores/
│   ├── cart-store.ts            # Zustand — local cart (persist)
│   └── wishlist-store.ts        # Zustand — heart/save (local for now)
├── features/
│   └── catalog/
│       ├── product-card.tsx
│       ├── product-grid.tsx     # TanStack Virtual
│       └── catalog-page.tsx
├── components/
│   ├── layout/
│   │   └── app-shell.tsx
│   └── theme-provider.tsx       # (existing)
├── router.tsx
├── App.tsx
└── main.tsx                     # QueryClientProvider + Router
```

---

## Full roadmap (your ecommerce vision)

Step 05 is the foundation. The remaining work spans frontend **and** backend:

| Step | Focus | Backend needed | Frontend |
|------|-------|----------------|----------|
| **05** (this) | Catalog + state foundations | ✅ categories/products API exists | Axios, Query, Virtual, Zustand scaffold |
| **06** | Auth + RBAC | Login, JWT/session, roles (`super_admin`, `cashier`, `user`) | Login page, `useAuthStore`, route guards |
| **07** | Admin CRUD | Categories CRUD, protect routes by role | Cashier: products/categories CRUD; tables + forms |
| **08** | Cart & checkout | Orders API, order number, `pending` status | Cart page, checkout → QR + order number |
| **09** | Cashier + Prestige | Accept order endpoint, prestige pass table/rules | Cashier scanner; Super Admin prestige UI |

### Role capabilities (target)

| Role | Can do |
|------|--------|
| **User** | Browse, cart, wishlist (heart), checkout → QR/order number, manage account |
| **Cashier** | CRUD products & categories, view purchase history, accept pending orders (payment verified offline), manage own account |
| **Super Admin** | Everything cashier can do + manage cashiers, grant/revoke/extend **Prestige Pass** (1 year, 30% off all products when single purchase ≥ ₱1,000 PHP) |

### Checkout flow (target — Step 08+)

```
User confirms cart
    → POST /api/v1/orders  (status: pending)
    → Response: { order_number, qr_payload }
    → UI shows QR + order number

Cashier (offline payment received)
    → Scan QR or enter order number
    → GET /api/v1/orders/{order_number}
    → PATCH accept  (status: paid)
```

Payment happens **outside** the app — the system only tracks order state.

---

## Checklist (Step 05 only)

- [ ] 1. Install dependencies (`axios`, TanStack Query/Virtual, Zustand, React Router)
- [ ] 2. Add shadcn components (card, badge, skeleton, tabs)
- [ ] 3. Add `.env` + Vite proxy / `VITE_API_URL`
- [ ] 4. Create `types/api.ts` + axios client
- [ ] 5. TanStack Query hooks for categories & products
- [ ] 6. Zustand cart + wishlist stores
- [ ] 7. Catalog feature (virtualized grid + category filter)
- [ ] 8. App shell + router
- [ ] 9. Verify in browser against running `ws` API

---

## 1. Install dependencies

From repo root:

```bash
cd site
npm install axios @tanstack/react-query @tanstack/react-virtual zustand react-router-dom
npm install -D @tanstack/react-query-devtools
```

Add shadcn components (from `site/`):

```bash
npx shadcn@latest add card badge skeleton tabs scroll-area -c apps/web
```

---

## 2. Environment & Vite proxy

### `site/apps/web/.env.example`

```env
VITE_API_URL=http://localhost:8080
```

### `site/apps/web/.env`

Copy from example. Must match `CORS_ALLOWED_ORIGINS` in `ws/.env` (`http://localhost:5173`).

### Update `site/apps/web/vite.config.ts`

Optional dev proxy (avoids CORS issues during local dev — you already have CORS on the API, so this is optional):

```ts
import path from "path"
import tailwindcss from "@tailwindcss/vite"
import react from "@vitejs/plugin-react"
import { defineConfig } from "vite"

export default defineConfig({
  plugins: [react(), tailwindcss()],
  resolve: {
    alias: {
      "@": path.resolve(__dirname, "./src"),
    },
  },
  server: {
    port: 5173,
    proxy: {
      "/api": {
        target: "http://localhost:8080",
        changeOrigin: true,
      },
    },
  },
})
```

If you use the proxy, set `VITE_API_URL=` (empty) so requests go to `/api/v1/...` on the same origin. Otherwise keep `VITE_API_URL=http://localhost:8080`.

Add to `site/.gitignore` (if missing):

```gitignore
apps/web/.env
```

---

## 3. API types

### `site/apps/web/src/types/api.ts`

Mirror the Go API envelope and domain types:

```ts
export type ApiEnvelope<T> = {
  success: boolean
  message: string
  data: T
  errors: Record<string, string[]> | null
}

export type Category = {
  id: string
  name: string
  slug: string
  created_at: string
  updated_at: string
}

export type Product = {
  id: string
  category_id: string
  category_slug?: string
  name: string
  slug: string
  description: string | null
  price: string
  created_at: string
  updated_at: string
}

export type PageMeta = {
  page: number
  per_page: number
  total: number
  total_pages: number
}

export type PaginatedProducts = {
  items: Product[]
  meta: PageMeta
}

export type ProductListParams = {
  page?: number
  per_page?: number
  category_slug?: string
  q?: string
}

/** Placeholder for Step 06+ */
export type UserRole = "super_admin" | "cashier" | "user"
```

---

## 4. Axios client

### `site/apps/web/src/api/client.ts`

```ts
import axios, { type AxiosError } from "axios"

import type { ApiEnvelope } from "@/types/api"

const baseURL = import.meta.env.VITE_API_URL ?? ""

export const apiClient = axios.create({
  baseURL,
  headers: { "Content-Type": "application/json" },
})

export class ApiError extends Error {
  status: number
  errors: Record<string, string[]> | null

  constructor(message: string, status: number, errors: Record<string, string[]> | null) {
    super(message)
    this.name = "ApiError"
    this.status = status
    this.errors = errors
  }
}

export async function unwrap<T>(promise: Promise<{ data: ApiEnvelope<T> }>): Promise<T> {
  try {
    const { data } = await promise
    if (!data.success) {
      throw new ApiError(data.message, 400, data.errors)
    }
    return data.data
  } catch (err) {
    if (err instanceof ApiError) throw err
    const axiosErr = err as AxiosError<ApiEnvelope<unknown>>
    const body = axiosErr.response?.data
    throw new ApiError(
      body?.message ?? axiosErr.message ?? "Request failed",
      axiosErr.response?.status ?? 500,
      body?.errors ?? null,
    )
  }
}
```

### `site/apps/web/src/api/categories.ts`

```ts
import { apiClient, unwrap } from "@/api/client"
import type { Category } from "@/types/api"

export function fetchCategories() {
  return unwrap(apiClient.get<import("@/types/api").ApiEnvelope<Category[]>>("/api/v1/categories"))
}

export function fetchCategoryProducts(
  slug: string,
  params: { page?: number; per_page?: number; q?: string } = {},
) {
  return unwrap(
    apiClient.get<import("@/types/api").ApiEnvelope<import("@/types/api").PaginatedProducts>>(
      `/api/v1/categories/${slug}/products`,
      { params },
    ),
  )
}
```

### `site/apps/web/src/api/products.ts`

```ts
import { apiClient, unwrap } from "@/api/client"
import type { PaginatedProducts, ProductListParams } from "@/types/api"

export function fetchProducts(params: ProductListParams = {}) {
  return unwrap(
    apiClient.get<import("@/types/api").ApiEnvelope<PaginatedProducts>>("/api/v1/products", {
      params,
    }),
  )
}
```

> **Step 07:** Add `createProduct`, `updateProduct`, `deleteProduct` here for cashier CRUD.

---

## 5. TanStack Query

### `site/apps/web/src/lib/query-client.ts`

```ts
import { QueryClient } from "@tanstack/react-query"

export const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 30_000,
      retry: 1,
    },
  },
})
```

### `site/apps/web/src/hooks/query-keys.ts`

```ts
export const queryKeys = {
  categories: ["categories"] as const,
  products: (params: Record<string, unknown>) => ["products", params] as const,
  categoryProducts: (slug: string, params: Record<string, unknown>) =>
    ["category-products", slug, params] as const,
}
```

### `site/apps/web/src/hooks/use-categories.ts`

```ts
import { useQuery } from "@tanstack/react-query"

import { fetchCategories } from "@/api/categories"
import { queryKeys } from "@/hooks/query-keys"

export function useCategories() {
  return useQuery({
    queryKey: queryKeys.categories,
    queryFn: fetchCategories,
  })
}
```

### `site/apps/web/src/hooks/use-products.ts`

```ts
import { useQuery } from "@tanstack/react-query"

import { fetchProducts } from "@/api/products"
import { queryKeys } from "@/hooks/query-keys"
import type { ProductListParams } from "@/types/api"

export function useProducts(params: ProductListParams) {
  return useQuery({
    queryKey: queryKeys.products(params),
    queryFn: () => fetchProducts(params),
  })
}
```

---

## 6. Zustand stores (client state)

Cart and wishlist are **client-side for now**. Step 08 will sync cart to the server on checkout.

### `site/apps/web/src/stores/cart-store.ts`

```ts
import { create } from "zustand"
import { persist } from "zustand/middleware"

import type { Product } from "@/types/api"

export type CartItem = {
  product: Product
  quantity: number
}

type CartState = {
  items: CartItem[]
  addItem: (product: Product, quantity?: number) => void
  removeItem: (productId: string) => void
  updateQuantity: (productId: string, quantity: number) => void
  clearCart: () => void
  totalItems: () => number
  subtotal: () => number
}

export const useCartStore = create<CartState>()(
  persist(
    (set, get) => ({
      items: [],
      addItem: (product, quantity = 1) =>
        set((state) => {
          const existing = state.items.find((i) => i.product.id === product.id)
          if (existing) {
            return {
              items: state.items.map((i) =>
                i.product.id === product.id
                  ? { ...i, quantity: i.quantity + quantity }
                  : i,
              ),
            }
          }
          return { items: [...state.items, { product, quantity }] }
        }),
      removeItem: (productId) =>
        set((state) => ({
          items: state.items.filter((i) => i.product.id !== productId),
        })),
      updateQuantity: (productId, quantity) =>
        set((state) => ({
          items:
            quantity <= 0
              ? state.items.filter((i) => i.product.id !== productId)
              : state.items.map((i) =>
                  i.product.id === productId ? { ...i, quantity } : i,
                ),
        })),
      clearCart: () => set({ items: [] }),
      totalItems: () => get().items.reduce((sum, i) => sum + i.quantity, 0),
      subtotal: () =>
        get().items.reduce(
          (sum, i) => sum + parseFloat(i.product.price) * i.quantity,
          0,
        ),
    }),
    { name: "cart-storage" },
  ),
)
```

### `site/apps/web/src/stores/wishlist-store.ts`

```ts
import { create } from "zustand"
import { persist } from "zustand/middleware"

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
          return {
            items: exists
              ? state.items.filter((p) => p.id !== product.id)
              : [...state.items, product],
          }
        }),
      has: (productId) => get().items.some((p) => p.id === productId),
    }),
    { name: "wishlist-storage" },
  ),
)
```

### `site/apps/web/src/stores/auth-store.ts` (scaffold for Step 06)

```ts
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
```

> Wire `apiClient` interceptors to attach `Authorization: Bearer ${token}` in Step 06.

---

## 7. Catalog UI (TanStack Virtual)

### `site/apps/web/src/features/catalog/product-card.tsx`

```tsx
import { Heart, ShoppingCart } from "lucide-react"

import { Badge } from "@workspace/ui/components/badge"
import { Button } from "@workspace/ui/components/button"
import {
  Card,
  CardContent,
  CardFooter,
  CardHeader,
  CardTitle,
} from "@workspace/ui/components/card"
import type { Product } from "@/types/api"
import { useCartStore } from "@/stores/cart-store"
import { useWishlistStore } from "@/stores/wishlist-store"

type Props = {
  product: Product
}

export function ProductCard({ product }: Props) {
  const addItem = useCartStore((s) => s.addItem)
  const { toggle, has } = useWishlistStore()
  const saved = has(product.id)

  return (
    <Card className="flex h-full flex-col">
      <CardHeader className="pb-2">
        <div className="flex items-start justify-between gap-2">
          <CardTitle className="line-clamp-2 text-base">{product.name}</CardTitle>
          <Button
            variant="ghost"
            size="icon-sm"
            aria-label={saved ? "Remove from wishlist" : "Save product"}
            onClick={() => toggle(product)}
          >
            <Heart className={saved ? "fill-current text-red-500" : ""} />
          </Button>
        </div>
        {product.category_slug && (
          <Badge variant="secondary">{product.category_slug}</Badge>
        )}
      </CardHeader>
      <CardContent className="flex-1 text-sm text-muted-foreground">
        <p className="line-clamp-3">{product.description ?? "No description."}</p>
        <p className="mt-3 text-lg font-semibold text-foreground">
          ₱{product.price}
        </p>
      </CardContent>
      <CardFooter>
        <Button className="w-full" onClick={() => addItem(product, 1)}>
          <ShoppingCart />
          Add to cart
        </Button>
      </CardFooter>
    </Card>
  )
}
```

### `site/apps/web/src/features/catalog/product-grid.tsx`

Virtualized grid — only renders visible rows (good when `per_page` is large or you move to infinite scroll in Step 07).

> **React Compiler note:** TanStack Virtual's `useVirtualizer` triggers an ESLint `react-hooks/incompatible-library` warning. The eslint-disable comment below is intentional.

```tsx
import { useEffect, useRef, useState } from "react"
import { useVirtualizer } from "@tanstack/react-virtual"

import { Skeleton } from "@workspace/ui/components/skeleton"
import type { Product } from "@/types/api"
import { ProductCard } from "@/features/catalog/product-card"

const ROW_HEIGHT = 320
const GAP = 16

type Props = {
  products: Product[]
  isLoading?: boolean
}

function useColumnCount() {
  const [columns, setColumns] = useState(1)

  useEffect(() => {
    const media = window.matchMedia("(min-width: 768px)")
    const update = () => setColumns(media.matches ? 3 : 1)
    update()
    media.addEventListener("change", update)
    return () => media.removeEventListener("change", update)
  }, [])

  return columns
}

export function ProductGrid({ products, isLoading }: Props) {
  "use no memo"

  const parentRef = useRef<HTMLDivElement>(null)
  const columns = useColumnCount()
  const rowCount = Math.ceil(products.length / columns)

  // TanStack Virtual opts out of React Compiler memoization by design.
  // eslint-disable-next-line react-hooks/incompatible-library -- useVirtualizer returns unstable function refs
  const virtualizer = useVirtualizer({
    count: isLoading ? 3 : rowCount,
    getScrollElement: () => parentRef.current,
    estimateSize: () => ROW_HEIGHT + GAP,
    overscan: 2,
  })

  if (!isLoading && products.length === 0) {
    return (
      <p className="py-12 text-center text-muted-foreground">No products found.</p>
    )
  }

  return (
    <div ref={parentRef} className="h-[70vh] overflow-auto">
      <div style={{ height: virtualizer.getTotalSize(), position: "relative" }}>
        {virtualizer.getVirtualItems().map((virtualRow) => {
          const startIndex = virtualRow.index * columns
          const rowProducts = products.slice(startIndex, startIndex + columns)

          return (
            <div
              key={virtualRow.key}
              className="absolute left-0 grid w-full grid-cols-1 gap-4 md:grid-cols-3"
              style={{
                height: virtualRow.size,
                transform: `translateY(${virtualRow.start}px)`,
              }}
            >
              {isLoading
                ? Array.from({ length: columns }).map((_, i) => (
                    <Skeleton key={i} className="h-[300px] rounded-xl" />
                  ))
                : rowProducts.map((product) => (
                    <ProductCard key={product.id} product={product} />
                  ))}
            </div>
          )
        })}
      </div>
    </div>
  )
}
```

### `site/apps/web/src/features/catalog/catalog-page.tsx`

```tsx
import { useState } from "react"

import { Tabs, TabsList, TabsTrigger } from "@workspace/ui/components/tabs"
import { Badge } from "@workspace/ui/components/badge"
import { Button } from "@workspace/ui/components/button"
import { ProductGrid } from "@/features/catalog/product-grid"
import { useCategories } from "@/hooks/use-categories"
import { useProducts } from "@/hooks/use-products"
import { useCartStore } from "@/stores/cart-store"

export function CatalogPage() {
  const [categorySlug, setCategorySlug] = useState<string>("")
  const [page, setPage] = useState(1)

  const { data: categories = [], isLoading: categoriesLoading } = useCategories()
  const { data, isLoading, isError, error } = useProducts({
    page,
    per_page: 15,
    category_slug: categorySlug || undefined,
  })

  const cartCount = useCartStore((s) => s.totalItems())

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-semibold">Shop</h1>
          <p className="text-sm text-muted-foreground">
            Browse products from the Go API
          </p>
        </div>
        <Badge variant="outline">Cart: {cartCount} item(s)</Badge>
      </div>

      <Tabs
        value={categorySlug || "all"}
        onValueChange={(v) => {
          setCategorySlug(v === "all" ? "" : v)
          setPage(1)
        }}
      >
        <TabsList>
          <TabsTrigger value="all" disabled={categoriesLoading}>
            All
          </TabsTrigger>
          {categories.map((c) => (
            <TabsTrigger key={c.id} value={c.slug}>
              {c.name}
            </TabsTrigger>
          ))}
        </TabsList>
      </Tabs>

      {isError && (
        <p className="text-destructive text-sm">
          {(error as Error).message ?? "Failed to load products"}
        </p>
      )}

      <ProductGrid products={data?.items ?? []} isLoading={isLoading} />

      {data && data.meta.total_pages > 1 && (
        <div className="flex items-center justify-center gap-2">
          <Button
            variant="outline"
            disabled={page <= 1}
            onClick={() => setPage((p) => p - 1)}
          >
            Previous
          </Button>
          <span className="text-sm text-muted-foreground">
            Page {data.meta.page} of {data.meta.total_pages}
          </span>
          <Button
            variant="outline"
            disabled={page >= data.meta.total_pages}
            onClick={() => setPage((p) => p + 1)}
          >
            Next
          </Button>
        </div>
      )}
    </div>
  )
}
```

---

## 8. Layout & router

> **shadcn/ui + Base UI:** This template uses `@base-ui/react`, not Radix. Buttons do **not** support `asChild`. Use `render={<Link to="..." />}` and `nativeButton={false}` to compose with React Router links.

### `site/apps/web/src/components/layout/app-shell.tsx`

```tsx
import { Link, Outlet } from "react-router-dom"
import { ShoppingCart, Store } from "lucide-react"

import { Button } from "@workspace/ui/components/button"
import { Badge } from "@workspace/ui/components/badge"
import { useCartStore } from "@/stores/cart-store"

export function AppShell() {
  const cartCount = useCartStore((s) => s.totalItems())

  return (
    <div className="min-h-svh bg-background">
      <header className="border-b">
        <div className="mx-auto flex h-14 max-w-6xl items-center justify-between px-4">
          <Link to="/" className="flex items-center gap-2 font-semibold">
            <Store className="size-5" />
            Ecommerce
          </Link>
          <nav className="flex items-center gap-2">
            <Button variant="ghost" render={<Link to="/" />} nativeButton={false}>
              Shop
            </Button>
            {/* Step 08: /cart, Step 06: /login, Step 07: /admin */}
            <Button
              variant="outline"
              className="gap-2"
              render={<Link to="/cart" />}
              nativeButton={false}
            >
              <ShoppingCart className="size-4" />
              {cartCount > 0 && <Badge>{cartCount}</Badge>}
            </Button>
          </nav>
        </div>
      </header>
      <main className="mx-auto max-w-6xl px-4 py-6">
        <Outlet />
      </main>
    </div>
  )
}
```

### `site/apps/web/src/router.tsx`

```tsx
import { createBrowserRouter } from "react-router-dom"

import { AppShell } from "@/components/layout/app-shell"
import { CatalogPage } from "@/features/catalog/catalog-page"

export const router = createBrowserRouter([
  {
    path: "/",
    element: <AppShell />,
    children: [
      { index: true, element: <CatalogPage /> },
      // Step 08: { path: "cart", element: <CartPage /> },
      // Step 06: { path: "login", element: <LoginPage /> },
      // Step 07: { path: "admin", element: <RequireRole roles={['cashier','super_admin']}><AdminLayout /></RequireRole> },
    ],
  },
])
```

### Update `site/apps/web/src/App.tsx`

```tsx
import { RouterProvider } from "react-router-dom"

import { router } from "@/router"

export function App() {
  return <RouterProvider router={router} />
}
```

### Update `site/apps/web/src/main.tsx`

```tsx
import { StrictMode } from "react"
import { createRoot } from "react-dom/client"
import { QueryClientProvider } from "@tanstack/react-query"
import { ReactQueryDevtools } from "@tanstack/react-query-devtools"

import "@workspace/ui/globals.css"
import { App } from "./App.tsx"
import { ThemeProvider } from "@/components/theme-provider.tsx"
import { queryClient } from "@/lib/query-client"

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <ThemeProvider>
      <QueryClientProvider client={queryClient}>
        <App />
        <ReactQueryDevtools initialIsOpen={false} />
      </QueryClientProvider>
    </ThemeProvider>
  </StrictMode>,
)
```

---

## 9. Verify

**Terminal 1 — Go API**

```bash
cd ws
go run ./cmd/api
```

**Terminal 2 — React**

```bash
cd site
npm run dev
```

Open `http://localhost:5173`:

- [ ] Categories tabs load (Electronics, Books, …)
- [ ] Product cards show name, price (₱), description
- [ ] Pagination works when you have enough products
- [ ] **Add to cart** updates header badge (Zustand persist — refresh page, cart remains)
- [ ] **Heart** toggles wishlist state
- [ ] React Query Devtools shows cached queries
- [ ] No CORS errors in browser console

---

## State ownership cheat sheet

| Data | Where | Why |
|------|-------|-----|
| Products, categories | TanStack Query | From server; cache + refetch |
| Cart, wishlist (now) | Zustand + persist | Client-only until checkout API |
| Auth session (later) | Zustand | Token + role for RBAC guards |
| Form inputs, modals | React `useState` | Local UI — don't put in Zustand |

Use **`useQuery` mutations** (`useMutation`) for CRUD in Step 07 — invalidates `queryKeys.products` on success.

---

## Common mistakes

| Problem | Fix |
|---------|-----|
| CORS error | Ensure `ws/.env` has `CORS_ALLOWED_ORIGINS=http://localhost:5173` and API restarted |
| `Network Error` | Is `go run ./cmd/api` running? Check `VITE_API_URL` |
| Empty categories | Run `make seed` in `ws/` |
| `@workspace/ui/...` not found | Run shadcn add from `site/` with `-c apps/web` |
| `asChild` does not exist on Button | shadcn Base UI uses `render={<Link />}` + `nativeButton={false}`, not Radix `asChild` |
| `addItem` expected 2 arguments | Pass quantity: `addItem(product, 1)` or type as `quantity?: number` in cart store |
| `useVirtualizer` ESLint warning | Add `"use no memo"` on the component + `eslint-disable-next-line react-hooks/incompatible-library` |
| Virtual list layout jump | Tune `ROW_HEIGHT` to match card height |
| Cart badge stuck at 0 | Use `useCartStore((s) => s.totalItems())` — call the function |

---

## File map (Step 05 checklist)

| File | Action |
|------|--------|
| `apps/web/.env.example` | Create |
| `apps/web/vite.config.ts` | Update proxy (optional) |
| `src/types/api.ts` | Create |
| `src/api/client.ts` | Create |
| `src/api/categories.ts` | Create |
| `src/api/products.ts` | Create |
| `src/lib/query-client.ts` | Create |
| `src/hooks/query-keys.ts` | Create |
| `src/hooks/use-categories.ts` | Create |
| `src/hooks/use-products.ts` | Create |
| `src/stores/cart-store.ts` | Create |
| `src/stores/wishlist-store.ts` | Create |
| `src/stores/auth-store.ts` | Create (scaffold) |
| `src/features/catalog/*` | Create |
| `src/components/layout/app-shell.tsx` | Create |
| `src/router.tsx` | Create |
| `src/App.tsx` | Replace |
| `src/main.tsx` | Update |

---

## Done? What's next

### Step 06 — Auth & RBAC (`06-auth-rbac.md`)

**Backend (`ws/`):**

- Add `role` to users (`super_admin`, `cashier`, `user`)
- `POST /api/v1/auth/login`, `POST /api/v1/auth/register`
- JWT or session middleware
- Protect admin/order routes

**Frontend (`site/`):**

- Login/register pages
- `RequireRole` route wrapper
- Attach token in axios interceptor

### Step 07 — Admin CRUD (`07-admin-crud.md`)

- Cashier/Super Admin: product & category CRUD tables (shadcn Data Table + dialogs)
- TanStack Query `useMutation` + cache invalidation

### Step 08 — Cart & Checkout QR (`08-checkout-qr.md`)

- `POST /api/v1/orders` → `{ order_number, qr_payload, status: "pending" }`
- Cart page, checkout confirmation, QR display (`qrcode.react`)
- Prestige discount logic on backend (30% if pass active + subtotal ≥ ₱1000)

### Step 09 — Cashier & Prestige Admin (`09-cashier-prestige.md`)

- Cashier: lookup order by QR/number, mark `paid`
- Super Admin: manage cashiers, grant/revoke/extend prestige pass

Continue with **Step 06** when Step 05 checklist passes. Backend auth must come before frontend RBAC.
