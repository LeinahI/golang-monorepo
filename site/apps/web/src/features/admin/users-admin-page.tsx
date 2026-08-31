import { useState } from "react"
import { Pencil, Plus, Trash2 } from "lucide-react"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"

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
  createAdminUser,
  deleteAdminUser,
  fetchAdminUsers,
  updateAdminUser,
} from "@/api/users-admin"
import { usePermissions } from "@/hooks/use-permissions"
import type { AdminUser } from "@/types/api"

const ASSIGNABLE_ROLES = ["user", "cashier", "cashier_two"] as const

type UserFormState = {
  name: string
  email: string
  password: string
  roles: string[]
}

const emptyForm: UserFormState = {
  name: "",
  email: "",
  password: "",
  roles: ["user"],
}

export function UsersAdminPage() {
  const { can } = usePermissions()
  const qc = useQueryClient()
  const { data: users = [], isLoading, error } = useQuery({
    queryKey: ["admin", "users"],
    queryFn: fetchAdminUsers,
  })

  const [formOpen, setFormOpen] = useState(false)
  const [editing, setEditing] = useState<AdminUser | null>(null)
  const [deleting, setDeleting] = useState<AdminUser | null>(null)
  const [form, setForm] = useState<UserFormState>(emptyForm)
  const [formError, setFormError] = useState<string | null>(null)

  const createMutation = useMutation({
    mutationFn: createAdminUser,
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["admin", "users"] })
      setFormOpen(false)
      setForm(emptyForm)
    },
    onError: (err) =>
      setFormError(err instanceof Error ? err.message : "Create failed"),
  })

  const updateMutation = useMutation({
    mutationFn: ({
      id,
      input,
    }: {
      id: string
      input: Parameters<typeof updateAdminUser>[1]
    }) => updateAdminUser(id, input),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["admin", "users"] })
      setFormOpen(false)
      setEditing(null)
      setForm(emptyForm)
    },
    onError: (err) =>
      setFormError(err instanceof Error ? err.message : "Update failed"),
  })

  const deleteMutation = useMutation({
    mutationFn: deleteAdminUser,
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["admin", "users"] })
      setDeleting(null)
    },
  })

  function openCreate() {
    setEditing(null)
    setForm(emptyForm)
    setFormError(null)
    setFormOpen(true)
  }

  function openEdit(user: AdminUser) {
    setEditing(user)
    setForm({
      name: user.name,
      email: user.email,
      password: "",
      roles: user.roles.filter((r) => r !== "super_admin"),
    })
    setFormError(null)
    setFormOpen(true)
  }

  function toggleRole(slug: string) {
    setForm((prev) => {
      const has = prev.roles.includes(slug)
      const roles = has
        ? prev.roles.filter((r) => r !== slug)
        : [...prev.roles, slug]
      return { ...prev, roles: roles.length > 0 ? roles : prev.roles }
    })
  }

  function handleSubmit(e: React.FormEvent) {
    e.preventDefault()
    setFormError(null)
    if (editing) {
      updateMutation.mutate({
        id: editing.id,
        input: {
          name: form.name,
          email: form.email,
          ...(form.password ? { password: form.password } : {}),
          roles: form.roles,
        },
      })
    } else {
      createMutation.mutate({
        name: form.name,
        email: form.email,
        password: form.password,
        roles: form.roles,
      })
    }
  }

  if (isLoading) return <Skeleton className="h-48 w-full" />
  if (error) {
    return (
      <p className="text-destructive text-sm">
        {error instanceof Error ? error.message : "Failed to load users"}
      </p>
    )
  }

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <h1 className="text-2xl font-semibold">Users</h1>
        {can("users", "create") && (
          <Button className="gap-2" onClick={openCreate}>
            <Plus className="size-4" />
            Add user
          </Button>
        )}
      </div>

      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>Name</TableHead>
            <TableHead>Email</TableHead>
            <TableHead>Roles</TableHead>
            <TableHead className="w-[120px]" />
          </TableRow>
        </TableHeader>
        <TableBody>
          {users.map((user) => (
            <TableRow key={user.id}>
              <TableCell>{user.name}</TableCell>
              <TableCell>{user.email}</TableCell>
              <TableCell>{user.roles.join(", ")}</TableCell>
              <TableCell className="flex gap-1">
                {can("users", "update") && (
                  <Button
                    variant="ghost"
                    size="icon-sm"
                    onClick={() => openEdit(user)}
                  >
                    <Pencil className="size-4" />
                  </Button>
                )}
                {can("users", "delete") && (
                  <Button
                    variant="ghost"
                    size="icon-sm"
                    onClick={() => setDeleting(user)}
                  >
                    <Trash2 className="size-4" />
                  </Button>
                )}
              </TableCell>
            </TableRow>
          ))}
        </TableBody>
      </Table>

      <Dialog open={formOpen} onOpenChange={setFormOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>{editing ? "Edit user" : "Create user"}</DialogTitle>
          </DialogHeader>
          <form onSubmit={handleSubmit} className="space-y-4">
            <div className="space-y-2">
              <Label htmlFor="user-name">Name</Label>
              <Input
                id="user-name"
                value={form.name}
                onChange={(e) => setForm((f) => ({ ...f, name: e.target.value }))}
                required
              />
            </div>
            <div className="space-y-2">
              <Label htmlFor="user-email">Email</Label>
              <Input
                id="user-email"
                type="email"
                value={form.email}
                onChange={(e) => setForm((f) => ({ ...f, email: e.target.value }))}
                required
              />
            </div>
            <div className="space-y-2">
              <Label htmlFor="user-password">
                Password{editing ? " (leave blank to keep)" : ""}
              </Label>
              <Input
                id="user-password"
                type="password"
                value={form.password}
                onChange={(e) =>
                  setForm((f) => ({ ...f, password: e.target.value }))
                }
                required={!editing}
                minLength={8}
              />
            </div>
            <div className="space-y-2">
              <Label>Roles</Label>
              <div className="flex flex-wrap gap-2">
                {ASSIGNABLE_ROLES.map((slug) => (
                  <Button
                    key={slug}
                    type="button"
                    size="sm"
                    variant={form.roles.includes(slug) ? "default" : "outline"}
                    onClick={() => toggleRole(slug)}
                  >
                    {slug}
                  </Button>
                ))}
              </div>
            </div>
            {formError && (
              <p className="text-sm text-destructive">{formError}</p>
            )}
            <DialogFooter>
              <Button
                type="submit"
                disabled={createMutation.isPending || updateMutation.isPending}
              >
                {editing ? "Save" : "Create"}
              </Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>

      <AlertDialog open={!!deleting} onOpenChange={() => setDeleting(null)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Delete user?</AlertDialogTitle>
            <AlertDialogDescription>
              This will permanently remove {deleting?.email}.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Cancel</AlertDialogCancel>
            <AlertDialogAction
              onClick={() => deleting && deleteMutation.mutate(deleting.id)}
            >
              Delete
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  )
}