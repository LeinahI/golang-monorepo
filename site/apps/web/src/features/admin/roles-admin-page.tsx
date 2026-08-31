import { useMemo, useState } from "react"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"

import { Button } from "@workspace/ui/components/button"
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@workspace/ui/components/card"
import { Skeleton } from "@workspace/ui/components/skeleton"
import { fetchRoles, updateRolePermissions } from "@/api/roles-admin"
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

  const saveMutation = useMutation({
    mutationFn: ({ slug, keys }: { slug: string; keys: string[] }) =>
      updateRolePermissions(slug, keys),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["admin", "roles"] }),
  })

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

  return (
    <div className="space-y-6">
      <h1 className="text-2xl font-semibold">Role permissions</h1>
      <p className="text-sm text-muted-foreground">
        Edit permissions for staff roles. System roles (super_admin, user) are not editable here.
      </p>

      <div className="grid gap-6">
        {editableRoles.map((role) => (
          <Card key={role.slug}>
            <CardHeader className="flex flex-row items-center justify-between">
              <CardTitle className="text-base">
                {role.name}{" "}
                <span className="font-mono text-sm text-muted-foreground">
                  ({role.slug})
                </span>
              </CardTitle>
              {can("roles", "update") && (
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
              )}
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
    </div>
  )
}