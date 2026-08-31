import { useEffect, useState } from "react"
import { Pencil, Plus, Trash2 } from "lucide-react"

import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@workspace/ui/components/alert-dialog"
import { Button } from "@workspace/ui/components/button"
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@workspace/ui/components/dialog"
import { Input } from "@workspace/ui/components/input"
import { Label } from "@workspace/ui/components/label"
import { Skeleton } from "@workspace/ui/components/skeleton"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@workspace/ui/components/table"
import {
  useCreateProduct,
  useDeleteProduct,
  useUpdateProduct,
} from "@/hooks/use-admin-products"
import { useCategories } from "@/hooks/use-categories"
import { usePermissions } from "@/hooks/use-permissions"
import { useProducts } from "@/hooks/use-products"
import type { Product } from "@/types/api"

export function ProductsAdminPage() {
  const { can } = usePermissions()
  const { data, isLoading, error } = useProducts({ page: 1, per_page: 100 })
  const deleteMutation = useDeleteProduct()

  const [formOpen, setFormOpen] = useState(false)
  const [editing, setEditing] = useState<Product | null>(null)
  const [deleting, setDeleting] = useState<Product | null>(null)

  const products = data?.items ?? []

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <h1 className="text-2xl font-semibold">Products</h1>
        {can("products", "create") && (
          <Button
            className="gap-2"
            onClick={() => {
              setEditing(null)
              setFormOpen(true)
            }}
          >
            <Plus className="size-4" />
            Add product
          </Button>
        )}
      </div>

      {isLoading && (
        <div className="space-y-2">
          <Skeleton className="h-10 w-full" />
          <Skeleton className="h-10 w-full" />
          <Skeleton className="h-10 w-full" />
        </div>
      )}

      {error && (
        <p className="text-sm text-destructive">
          {error instanceof Error ? error.message : "Failed to load products"}
        </p>
      )}

      {!isLoading && !error && (
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Name</TableHead>
              <TableHead>Slug</TableHead>
              <TableHead>Price</TableHead>
              <TableHead>Remaining</TableHead>
              <TableHead>Category</TableHead>
              {(can("products", "update") || can("products", "delete")) && (
                <TableHead className="w-[120px]">Actions</TableHead>
              )}
            </TableRow>
          </TableHeader>
          <TableBody>
            {products.length === 0 ? (
              <TableRow>
                <TableCell colSpan={6} className="text-muted-foreground">
                  No products yet.
                </TableCell>
              </TableRow>
            ) : (
              products.map((product) => (
                <TableRow key={product.id}>
                  <TableCell>{product.name}</TableCell>
                  <TableCell>{product.slug}</TableCell>
                  <TableCell>{product.price}</TableCell>
                  <TableCell>{product.stock}</TableCell>
                  <TableCell>{product.category_slug ?? "—"}</TableCell>
                  {(can("products", "update") || can("products", "delete")) && (
                    <TableCell>
                      <div className="flex gap-1">
                        {can("products", "update") && (
                          <Button
                            variant="ghost"
                            size="icon-sm"
                            aria-label="Edit product"
                            onClick={() => {
                              setEditing(product)
                              setFormOpen(true)
                            }}
                          >
                            <Pencil className="size-4" />
                          </Button>
                        )}
                        {can("products", "delete") && (
                          <Button
                            variant="ghost"
                            size="icon-sm"
                            aria-label="Delete product"
                            onClick={() => setDeleting(product)}
                          >
                            <Trash2 className="size-4" />
                          </Button>
                        )}
                      </div>
                    </TableCell>
                  )}
                </TableRow>
              ))
            )}
          </TableBody>
        </Table>
      )}

      <ProductFormDialog
        open={formOpen}
        product={editing}
        onOpenChange={setFormOpen}
      />

      <AlertDialog
        open={deleting !== null}
        onOpenChange={(open) => !open && setDeleting(null)}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Delete product?</AlertDialogTitle>
            <AlertDialogDescription>
              This permanently removes{" "}
              <strong>{deleting?.name ?? "this product"}</strong>.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Cancel</AlertDialogCancel>
            <AlertDialogAction
              variant="destructive"
              disabled={deleteMutation.isPending}
              onClick={() => {
                if (!deleting) return
                deleteMutation.mutate(deleting.id, {
                  onSuccess: () => setDeleting(null),
                })
              }}
            >
              Delete
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  )
}

type ProductFormDialogProps = {
  open: boolean
  product: Product | null
  onOpenChange: (open: boolean) => void
}

function ProductFormDialog({
  open,
  product,
  onOpenChange,
}: ProductFormDialogProps) {
  const isEdit = product !== null
  const { data: categories = [] } = useCategories()
  const createMutation = useCreateProduct()
  const updateMutation = useUpdateProduct()

  const [categoryId, setCategoryId] = useState("")
  const [name, setName] = useState("")
  const [slug, setSlug] = useState("")
  const [description, setDescription] = useState("")
  const [price, setPrice] = useState("")
  const [stock, setStock] = useState("0")
  const [formError, setFormError] = useState<string | null>(null)

  const pending = createMutation.isPending || updateMutation.isPending

  function resolveCategoryId(p: Product | null) {
    if (!p) return categories[0]?.id ?? ""
    if (p.category_id) return p.category_id
    if (p.category_slug) {
      return categories.find((c) => c.slug === p.category_slug)?.id ?? ""
    }
    return categories[0]?.id ?? ""
  }

  useEffect(() => {
    if (!open) return
    setCategoryId(resolveCategoryId(product))
    setName(product?.name ?? "")
    setSlug(product?.slug ?? "")
    setDescription(product?.description ?? "")
    setPrice(product?.price ?? "")
    setStock(String(product?.stock ?? 0))
    setFormError(null)
  }, [open, product, categories])

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>{isEdit ? "Edit product" : "New product"}</DialogTitle>
        </DialogHeader>
        <form
          className="space-y-4"
          onSubmit={(e) => {
            e.preventDefault()
            setFormError(null)

            const stockNum = parseInt(stock, 10)
            if (Number.isNaN(stockNum) || stockNum < 0) {
              setFormError("Remaining stock must be 0 or greater")
              return
            }

            const payload = {
              category_id: categoryId,
              name: name.trim(),
              slug: slug.trim().toLowerCase(),
              description: description.trim() || null,
              price: price.trim(),
              stock: stockNum,
            }

            if (isEdit && product) {
              updateMutation.mutate(
                { id: product.id, input: payload },
                {
                  onSuccess: () => onOpenChange(false),
                  onError: (err) =>
                    setFormError(
                      err instanceof Error ? err.message : "Update failed"
                    ),
                }
              )
            } else {
              createMutation.mutate(payload, {
                onSuccess: () => onOpenChange(false),
                onError: (err) =>
                  setFormError(
                    err instanceof Error ? err.message : "Create failed"
                  ),
              })
            }
          }}
        >
          <div className="space-y-2">
            <Label htmlFor="product-category">Category</Label>
            <select
              id="product-category"
              className="h-9 w-full rounded-md border border-input bg-background px-3 text-sm"
              value={categoryId}
              onChange={(e) => setCategoryId(e.target.value)}
              required
            >
              <option value="" disabled>
                Select category
              </option>
              {categories.map((c) => (
                <option key={c.id} value={c.id}>
                  {c.name}
                </option>
              ))}
            </select>
          </div>
          <div className="space-y-2">
            <Label htmlFor="product-name">Name</Label>
            <Input
              id="product-name"
              value={name}
              onChange={(e) => setName(e.target.value)}
              required
            />
          </div>
          <div className="space-y-2">
            <Label htmlFor="product-slug">Slug</Label>
            <Input
              id="product-slug"
              value={slug}
              onChange={(e) => setSlug(e.target.value)}
              required
            />
          </div>
          <div className="space-y-2">
            <Label htmlFor="product-description">Description</Label>
            <Input
              id="product-description"
              value={description}
              onChange={(e) => setDescription(e.target.value)}
            />
          </div>
          <div className="space-y-2">
            <Label htmlFor="product-price">Price</Label>
            <Input
              id="product-price"
              value={price}
              onChange={(e) => setPrice(e.target.value)}
              placeholder="19.99"
              required
            />
          </div>
          <div className="space-y-2">
            <Label htmlFor="product-stock">Remaining stock</Label>
            <Input
              id="product-stock"
              type="number"
              min={0}
              value={stock}
              onChange={(e) => setStock(e.target.value)}
              required
            />
          </div>
          {formError && <p className="text-sm text-destructive">{formError}</p>}
          <DialogFooter>
            <Button
              type="button"
              variant="outline"
              onClick={() => onOpenChange(false)}
            >
              Cancel
            </Button>
            <Button type="submit" disabled={pending}>
              {pending ? "Saving…" : isEdit ? "Save changes" : "Create"}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}
