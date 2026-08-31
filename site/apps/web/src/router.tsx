import { createBrowserRouter } from "react-router-dom"

import { RequireAuth } from "@/components/auth/require-auth"
import { RequirePermission } from "@/components/auth/require-permission"
import { AppShell } from "@/components/layout/app-shell"
import { AdminIndexRedirect } from "@/features/admin/admin-index-redirect"
import { AdminLayout } from "@/features/admin/admin-layout"
import { CategoriesAdminPage } from "@/features/admin/categories-admin-page"
import { ProductsAdminPage } from "@/features/admin/products-admin-page"
import { LoginPage } from "@/features/auth/login-page"
import { RegisterPage } from "@/features/auth/register-page"
import { CatalogPage } from "@/features/catalog/catalog-page"
import { CartPage } from "@/features/cart/cart-page"
import { CheckoutPage } from "@/features/checkout/checkout-page"
import { DashboardPage } from "./features/admin/dashboard-page"

export const router = createBrowserRouter([
  {
    path: "/",
    element: <AppShell />,
    children: [
      { index: true, element: <CatalogPage /> },
      { path: "login", element: <LoginPage /> },
      { path: "register", element: <RegisterPage /> },
    ],
  },
  {
    path: "/admin",
    element: <RequireAuth />,
    children: [
      {
        element: <AdminLayout />,
        children: [
          { index: true, element: <AdminIndexRedirect /> },
          {
            element: <RequirePermission resource="products" />,
            children: [
              { path: "dashboard", element: <DashboardPage /> },
              { path: "products", element: <ProductsAdminPage /> },
            ],
          },
          {
            element: <RequirePermission resource="categories" />,
            children: [
              { path: "categories", element: <CategoriesAdminPage /> },
            ],
          },
          { path: "cart", element: <CartPage /> },
          { path: "checkout", element: <CheckoutPage /> },
          // Step 09: prestige + payments pages behind RequirePermission
        ],
      },
    ],
  },
])
