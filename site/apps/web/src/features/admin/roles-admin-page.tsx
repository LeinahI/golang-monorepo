import { useEffect, useMemo, useState } from "react"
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
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@workspace/ui/components/card"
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
import { ApiError } from "@/api/client"
import {
  createRole,
  deleteRole,
  fetchRoles,
  updateRole,
  updateRolePermissions,
} from "@/api/roles-admin"
import { usePermissions } from "@/hooks/use-permissions"
import type { RoleWithPermissions } from "@/types/api"

const RESOURCES = [
  "categories",
  "products",
  "user_prestige",
  "payments",
  "roles",
  "users",
] as const

const ACTIONS = ["create", "read", "update", "delete"] as const

const NON_EDITABLE_SLUGS = new Set(["super_admin", "user"])

function permissionKey(resource: string, action: string) {
  return `${resource}:${action}`
}

function collectAllPermissionKeys(roles: RoleWithPermissions[]) {
  const keys = new Set<string>()
  for (const role of roles) {
    for (const perm of role.permissions) {
      keys.add(permissionKey(perm.resource, perm.action))
    }
  }
  for (const resource of RESOURCES) {
    for (const action of ACTIONS) {
      keys.add(permissionKey(resource, action))
    }
  }
  return [...keys].sort()
}

function formatRoleError(err: unknown, fallback: string) {
  if (err instanceof ApiError) return err.message
  if (err instanceof Error) return err.message
  return fallback
}

export function RolesAdminPage() {
  const { can } = usePermissions()
  const qc = useQueryClient()
  const { data: roles = [], isLoading, error } = useQuery({
    queryKey: ["admin", "roles"],
    queryFn: fetchRoles,
  })

  const editableRoles = useMemo(
    () => roles.filter((r) => !NON_EDITABLE_SLUGS.has(r.slug)),
    [roles],
  )

  const allKeys = useMemo(() => collectAllPermissionKeys(roles), [roles])
  const [draft, setDraft] = useState<Record<string, string[]>>({})

  const [formOpen, setFormOpen] = useState(false)
  const [editing, setEditing] = useState<RoleWithPermissions | null>(null)
  const [deleting, setDeleting] = useState<RoleWithPermissions | null>(null)
  const [name, setName] = useState("")
  const [slug, setSlug] = useState("")
  const [formError, setFormError] = useState<string | null>(null)

  const saveMutation = useMutation({
    mutationFn: ({ slug, keys }: { slug: string; keys: string[] }) =>
      updateRolePermissions(slug, keys),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["admin", "roles"] }),
  })

  const createMutation = useMutation({
    mutationFn: createRole,
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["admin", "roles"] })
      setFormOpen(false)
    },
    onError: (err) => setFormError(formatRoleError(err, "Create failed")),
  })

  const updateMutation = useMutation({
    mutationFn: ({ currentSlug, input }: { currentSlug: string; input: { name: string; slug: string } }) =>
      updateRole(currentSlug, input),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["admin", "roles"] })
      setFormOpen(false)
    },
    onError: (err) => setFormError(formatRoleError(err, "Update failed")),
  })

  const deleteMutation = useMutation({
    mutationFn: deleteRole,
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["admin", "roles"] })
      setDeleting(null)
    },
  })

  useEffect(() => {
    if (!formOpen) return
    setName(editing?.name ?? "")
    setSlug(editing?.slug ?? "")
    setFormError(null)
  }, [formOpen, editing])

  function selectedKeys(role: RoleWithPermissions): string[] {
    if (draft[role.slug]) return draft[role.slug]
    return role.permissions.map((p) => permissionKey(p.resource, p.action))
  }

  function toggleKey(roleSlug: string, role: RoleWithPermissions, key: string) {
    const current = new Set(selectedKeys(role))
    if (current.has(key)) current.delete(key)
    else current.add(key)
    setDraft((prev) => ({ ...prev, [roleSlug]: [...current].sort() }))
  }

  if (isLoading) return <Skeleton className="h-48 w-full" />
  if (error) {
    return (
      <p className="text-destructive text-sm">
        {error instanceof Error ? error.message : "Failed to load roles"}
      </p>
    )
  }

  const isEditForm = editing !== null
  const formPending = createMutation.isPending || updateMutation.isPending

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-semibold">Role permissions</h1>
          <p className="text-sm text-muted-foreground">
            Manage staff roles and permissions. System roles (super_admin, user) are not editable here.
          </p>
        </div>
        {can("roles", "create") && (
          <Button
            className="gap-2"
            onClick={() => {
              setEditing(null)
              setFormOpen(true)
            }}
          >
            <Plus className="size-4" />
            Create role
          </Button>
        )}
      </div>

      <div className="grid gap-6">
        {editableRoles.map((role) => (
          <Card key={role.slug}>
            <CardHeader className="flex flex-row items-center justify-between gap-4">
              <div>
                <CardTitle className="text-base">
                  {role.name}{" "}
                  <span className="font-mono text-sm text-muted-foreground">
                    ({role.slug})
                  </span>
                </CardTitle>
                <p className="text-muted-foreground text-sm">
                  {role.user_count} user(s) assigned
                </p>
              </div>
              <div className="flex gap-1">
                {can("roles", "update") && (
                  <>
                    <Button
                      variant="ghost"
                      size="icon-sm"
                      aria-label="Edit role"
                      onClick={() => {
                        setEditing(role)
                        setFormOpen(true)
                      }}
                    >
                      <Pencil className="size-4" />
                    </Button>
                    <Button
                      size="sm"
                      disabled={saveMutation.isPending}
                      onClick={() =>
                        saveMutation.mutate({
                          slug: role.slug,
                          keys: selectedKeys(role),
                        })
                      }
                    >
                      Save
                    </Button>
                  </>
                )}
                {can("roles", "delete") && (
                  <Button
                    variant="ghost"
                    size="icon-sm"
                    aria-label="Delete role"
                    onClick={() => setDeleting(role)}
                  >
                    <Trash2 className="size-4" />
                  </Button>
                )}
              </div>
            </CardHeader>
            <CardContent>
              <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
                {RESOURCES.map((resource) => (
                  <div
                    key={resource}
                    className="flex flex-wrap gap-2 rounded-md border p-3"
                  >
                    <p className="w-full text-sm font-medium capitalize">
                      {resource.replace("_", " ")}
                    </p>
                    {ACTIONS.map((action) => {
                      const key = permissionKey(resource, action)
                      if (!allKeys.includes(key)) return null
                      const checked = selectedKeys(role).includes(key)
                      return (
                        <Button
                          key={key}
                          type="button"
                          size="sm"
                          variant={checked ? "default" : "outline"}
                          disabled={!can("roles", "update")}
                          onClick={() => toggleKey(role.slug, role, key)}
                        >
                          {action}
                        </Button>
                      )
                    })}
                  </div>
                ))}
              </div>
            </CardContent>
          </Card>
        ))}
      </div>

      <Dialog open={formOpen} onOpenChange={setFormOpen}>
        <DialogContent className="sm:max-w-md">
          <DialogHeader>
            <DialogTitle>{isEditForm ? "Edit role" : "Create role"}</DialogTitle>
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
              if (isEditForm && editing) {
                updateMutation.mutate({
                  currentSlug: editing.slug,
                  input: payload,
                })
              } else {
                createMutation.mutate(payload)
              }
            }}
          >
            <div className="space-y-2">
              <Label htmlFor="role-name">Name</Label>
              <Input
                id="role-name"
                value={name}
                onChange={(e) => setName(e.target.value)}
                required
              />
            </div>
            <div className="space-y-2">
              <Label htmlFor="role-slug">Slug</Label>
              <Input
                id="role-slug"
                value={slug}
                onChange={(e) => setSlug(e.target.value)}
                placeholder="inventory_clerk"
                required
              />
            </div>
            {formError && (
              <p className="text-destructive text-sm">{formError}</p>
            )}
            <DialogFooter>
              <Button
                type="button"
                variant="outline"
                onClick={() => setFormOpen(false)}
              >
                Cancel
              </Button>
              <Button type="submit" disabled={formPending}>
                {formPending ? "Saving…" : isEditForm ? "Save changes" : "Create"}
              </Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>

      <AlertDialog
        open={deleting !== null}
        onOpenChange={(open) => !open && setDeleting(null)}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Delete role?</AlertDialogTitle>
            <AlertDialogDescription>
              {deleting && deleting.user_count > 0 ? (
                <>
                  Cannot delete <strong>{deleting.name}</strong> —{" "}
                  {deleting.user_count} user(s) still have this role. Reassign them
                  first in Users admin.
                </>
              ) : (
                <>
                  This permanently removes{" "}
                  <strong>{deleting?.name ?? "this role"}</strong> and its
                  permission settings.
                </>
              )}
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Cancel</AlertDialogCancel>
            <AlertDialogAction
              variant="destructive"
              disabled={
                deleteMutation.isPending ||
                (deleting?.user_count ?? 0) > 0
              }
              onClick={() => {
                if (!deleting || deleting.user_count > 0) return
                deleteMutation.mutate(deleting.slug)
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
