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