import { useQuery } from "@tanstack/react-query"

import { Badge } from "@workspace/ui/components/badge"
import { Skeleton } from "@workspace/ui/components/skeleton"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@workspace/ui/components/table"
import { fetchPrestigePasses } from "@/api/prestige-admin"

export function PrestigeAdminPage() {
  const { data: rows = [], isLoading, error } = useQuery({
    queryKey: ["admin", "prestige"],
    queryFn: fetchPrestigePasses,
  })

  if (isLoading) {
    return <Skeleton className="h-48 w-full" />
  }

  if (error) {
    return (
      <p className="text-destructive text-sm">
        {error instanceof Error ? error.message : "Failed to load prestige passes"}
      </p>
    )
  }

  return (
    <div className="space-y-4">
      <h1 className="text-2xl font-semibold">Prestige passes</h1>

      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>User</TableHead>
            <TableHead>Email</TableHead>
            <TableHead>Granted</TableHead>
            <TableHead>Expires</TableHead>
            <TableHead>Status</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          {rows.length === 0 ? (
            <TableRow>
              <TableCell colSpan={5} className="text-center text-muted-foreground">
                No prestige passes yet.
              </TableCell>
            </TableRow>
          ) : (
            rows.map((row) => (
              <TableRow key={row.id}>
                <TableCell>{row.user_name}</TableCell>
                <TableCell>{row.user_email}</TableCell>
                <TableCell>{new Date(row.granted_at).toLocaleString()}</TableCell>
                <TableCell>{new Date(row.expires_at).toLocaleString()}</TableCell>
                <TableCell>
                  <Badge variant={row.active ? "default" : "secondary"}>
                    {row.active ? "Active" : "Expired"}
                  </Badge>
                </TableCell>
              </TableRow>
            ))
          )}
        </TableBody>
      </Table>
    </div>
  )
}