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

import { RequireCustomer } from "@/components/auth/require-customer"
import { RequireStaff } from "@/components/auth/require-staff"
import { PaymentsAdminPage } from "@/features/admin/payments-admin-page"
import { PrestigeAdminPage } from "@/features/admin/prestige-admin-page"
import { RolesAdminPage } from "@/features/admin/roles-admin-page"
import { UsersAdminPage } from "@/features/admin/users-admin-page"

export const router = createBrowserRouter([
  {
    path: "/",
    element: <AppShell />,
    children: [
      {
        element: <RequireCustomer />,
        children: [
          { index: true, element: <CatalogPage /> },
          {
            element: <RequireAuth />,
            children: [
              { path: "cart", element: <CartPage /> },
              { path: "checkout", element: <CheckoutPage /> },
            ],
          },
        ],
      },
      { path: "login", element: <LoginPage /> },
      { path: "register", element: <RegisterPage /> },
    ],
  },
  {
    path: "/admin",
    element: <RequireAuth />,
    children: [
      {
        element: <RequireStaff />,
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
                children: [{ path: "categories", element: <CategoriesAdminPage /> }],
              },
              {
                element: <RequirePermission resource="payments" />,
                children: [{ path: "payments", element: <PaymentsAdminPage /> }],
              },
              {
                element: <RequirePermission resource="user_prestige" />,
                children: [{ path: "prestige", element: <PrestigeAdminPage /> }],
              },
              {
                element: <RequirePermission resource="roles" action="read" />,
                children: [{ path: "roles", element: <RolesAdminPage /> }],
              },
              {
                element: <RequirePermission resource="users" action="read" />,
                children: [{ path: "users", element: <UsersAdminPage /> }],
              },
            ],
          },
        ],
      },
    ],
  },
])
