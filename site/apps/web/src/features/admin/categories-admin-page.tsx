import { useState } from "react"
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
  useCreateCategory,
  useDeleteCategory,
  useUpdateCategory,
} from "@/hooks/use-admin-categories"
import { useCategories } from "@/hooks/use-categories"
import { usePermissions } from "@/hooks/use-permissions"
import type { Category } from "@/types/api"

export function CategoriesAdminPage() {
  const { can } = usePermissions()
  const { data: categories = [], isLoading, error } = useCategories()
  const deleteMutation = useDeleteCategory()

  const [formOpen, setFormOpen] = useState(false)
  const [editing, setEditing] = useState<Category | null>(null)
  const [deleting, setDeleting] = useState<Category | null>(null)

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <h1 className="text-2xl font-semibold">Categories</h1>
        {can("categories", "create") && (
          <Button
            className="gap-2"
            onClick={() => {
              setEditing(null)
              setFormOpen(true)
            }}
          >
            <Plus className="size-4" />
            Add category
          </Button>
        )}
      </div>

      {isLoading && (
        <div className="space-y-2">
          <Skeleton className="h-10 w-full" />
          <Skeleton className="h-10 w-full" />
        </div>
      )}

      {error && (
        <p className="text-sm text-destructive">
          {error instanceof Error ? error.message : "Failed to load categories"}
        </p>
      )}

      {!isLoading && !error && (
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Name</TableHead>
              <TableHead>Slug</TableHead>
              {(can("categories", "update") || can("categories", "delete")) && (
                <TableHead className="w-[120px]">Actions</TableHead>
              )}
            </TableRow>
          </TableHeader>
          <TableBody>
            {categories.length === 0 ? (
              <TableRow>
                <TableCell colSpan={3} className="text-muted-foreground">
                  No categories yet.
                </TableCell>
              </TableRow>
            ) : (
              categories.map((category) => (
                <TableRow key={category.id}>
                  <TableCell>{category.name}</TableCell>
                  <TableCell>{category.slug}</TableCell>
                  {(can("categories", "update") ||
                    can("categories", "delete")) && (
                    <TableCell>
                      <div className="flex gap-1">
                        {can("categories", "update") && (
                          <Button
                            variant="ghost"
                            size="icon-sm"
                            aria-label="Edit category"
                            onClick={() => {
                              setEditing(category)
                              setFormOpen(true)
                            }}
                          >
                            <Pencil className="size-4" />
                          </Button>
                        )}
                        {can("categories", "delete") && (
                          <Button
                            variant="ghost"
                            size="icon-sm"
                            aria-label="Delete category"
                            onClick={() => setDeleting(category)}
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

      <CategoryFormDialog
        open={formOpen}
        category={editing}
        onOpenChange={setFormOpen}
      />

      <AlertDialog
        open={deleting !== null}
        onOpenChange={(open) => !open && setDeleting(null)}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Delete category?</AlertDialogTitle>
            <AlertDialogDescription>
              Categories with products cannot be deleted. This removes{" "}
              <strong>{deleting?.name ?? "this category"}</strong>.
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

type CategoryFormDialogProps = {
  open: boolean
  category: Category | null
  onOpenChange: (open: boolean) => void
}

function CategoryFormDialog({
  open,
  category,
  onOpenChange,
}: CategoryFormDialogProps) {
  const isEdit = category !== null
  const createMutation = useCreateCategory()
  const updateMutation = useUpdateCategory()

  const [name, setName] = useState("")
  const [slug, setSlug] = useState("")
  const [formError, setFormError] = useState<string | null>(null)

  const pending = createMutation.isPending || updateMutation.isPending

  function resetFromCategory(c: Category | null) {
    setName(c?.name ?? "")
    setSlug(c?.slug ?? "")
    setFormError(null)
  }

  return (
    <Dialog
      open={open}
      onOpenChange={(next) => {
        if (next) resetFromCategory(category)
        onOpenChange(next)
      }}
    >
      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>{isEdit ? "Edit category" : "New category"}</DialogTitle>
        </DialogHeader>
        <form
          className="space-y-4"
          onSubmit={(e) => {
            e.preventDefault()
            setFormError(null)

            const payload = {
              name: name.trim(),
              slug: slug.trim().toLowerCase(),
            }

            if (isEdit && category) {
              updateMutation.mutate(
                { id: category.id, input: payload },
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
            <Label htmlFor="category-name">Name</Label>
            <Input
              id="category-name"
              value={name}
              onChange={(e) => setName(e.target.value)}
              required
            />
          </div>
          <div className="space-y-2">
            <Label htmlFor="category-slug">Slug</Label>
            <Input
              id="category-slug"
              value={slug}
              onChange={(e) => setSlug(e.target.value)}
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
