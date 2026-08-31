import { toast } from "@workspace/ui/components/toast"

export const notify = {
  // —— Auth (shop + admin) ——
  loggedIn(name: string) {
    toast.add({
      type: "success",
      title: "Logged in",
      description: `Welcome back, ${name}.`,
    })
  },

  loggedOut() {
    toast.add({
      type: "info",
      title: "Logged out",
      description: "You have been signed out.",
    })
  },

  registered(name: string) {
    toast.add({
      type: "success",
      title: "Account created",
      description: `Welcome, ${name}!`,
    })
  },

  authError(message: string) {
    toast.add({
      type: "error",
      title: "Authentication failed",
      description: message,
    })
  },

  // —— Shop (customer) ——
  addedToCart(productName: string) {
    toast.add({
      type: "success",
      title: "Added to cart",
      description: productName,
    })
  },

  addedToWishlist(productName: string) {
    toast.add({
      type: "success",
      title: "Saved to wishlist",
      description: productName,
    })
  },

  removedFromWishlist(productName: string) {
    toast.add({
      type: "info",
      title: "Removed from wishlist",
      description: productName,
    })
  },

  // —— Admin CRUD (generic) ——
  created(entity: string, name: string) {
    toast.add({
      type: "success",
      title: `${entity} created`,
      description: name,
    })
  },

  updated(entity: string, name: string) {
    toast.add({
      type: "success",
      title: `${entity} updated`,
      description: name,
    })
  },

  deleted(entity: string, name: string) {
    toast.add({
      type: "success",
      title: `${entity} deleted`,
      description: name,
    })
  },

  saved(entity: string) {
    toast.add({
      type: "success",
      title: "Saved",
      description: entity,
    })
  },

  error(title: string, message?: string) {
    toast.add({
      type: "error",
      title,
      description: message,
    })
  },

  // —— Counter / orders ——
  paymentConfirmed(orderNumber: string) {
    toast.add({
      type: "success",
      title: "Payment confirmed",
      description: orderNumber,
    })
  },

  orderCancelled(orderNumber: string) {
    toast.add({
      type: "warning",
      title: "Order cancelled",
      description: orderNumber,
    })
  },
}