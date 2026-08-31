import { createBrowserRouter } from "react-router-dom"

import { RequireAuth } from "@/components/auth/require-auth"
import { RequireRole } from "@/components/auth/require-role"
import { AppShell } from "@/components/layout/app-shell"
import { LoginPage } from "@/features/auth/login-page"
import { RegisterPage } from "@/features/auth/register-page"
import { CatalogPage } from "@/features/catalog/catalog-page"

export const router = createBrowserRouter([
  {
    path: "/",
    element: <AppShell />,
    children: [
      { index: true, element: <CatalogPage /> },
      { path: "login", element: <LoginPage /> },
      { path: "register", element: <RegisterPage /> },
      {
        element: <RequireAuth />,
        children: [
          // Step 08: { path: "cart", element: <CartPage /> },
        ],
      },
      {
        element: <RequireRole roles={["cashier", "super_admin"]} />,
        children: [
          // Step 07: { path: "admin", element: <AdminPage /> },
        ],
      },
    ],
  },
])