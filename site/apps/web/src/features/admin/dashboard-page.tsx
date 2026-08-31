import { useQuery } from "@tanstack/react-query"
import { Bar, BarChart, CartesianGrid, XAxis, Pie, PieChart, Cell } from "recharts"

import { Card, CardContent, CardHeader, CardTitle } from "@workspace/ui/components/card"
import {
  ChartContainer,
  ChartTooltip,
  ChartTooltipContent,
} from "@workspace/ui/components/chart"
import { Skeleton } from "@workspace/ui/components/skeleton"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@workspace/ui/components/table"
import { fetchDashboardStats, fetchDashboardCharts } from "@/api/dashboard"

const STATUS_COLORS: Record<string, string> = {
  pending: "hsl(var(--chart-1))",
  paid: "hsl(var(--chart-2))",
  cancelled: "hsl(var(--chart-3))",
}

export function DashboardPage() {
  const statsQuery = useQuery({
    queryKey: ["admin", "dashboard", "stats"],
    queryFn: fetchDashboardStats,
  })
  const chartsQuery = useQuery({
    queryKey: ["admin", "dashboard", "charts"],
    queryFn: fetchDashboardCharts,
  })

  if (statsQuery.isLoading || chartsQuery.isLoading) {
    return <Skeleton className="h-96 w-full" />
  }

  const stats = statsQuery.data
  const charts = chartsQuery.data
  if (!stats || !charts) return null

  const cards = [
    { label: "Total sales (paid)", value: `₱${stats.total_sales}` },
    { label: "Pending orders", value: stats.pending_orders },
    { label: "Total users", value: stats.total_users },
    { label: "Active prestige", value: stats.active_prestige },
  ]

  return (
    <div className="space-y-8">
      <h1 className="text-2xl font-semibold">Dashboard</h1>

      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        {cards.map((c) => (
          <Card key={c.label}>
            <CardHeader className="pb-2">
              <CardTitle className="text-sm font-medium text-muted-foreground">
                {c.label}
              </CardTitle>
            </CardHeader>
            <CardContent>
              <p className="text-2xl font-semibold">{c.value}</p>
            </CardContent>
          </Card>
        ))}
      </div>

      <div className="grid gap-6 lg:grid-cols-2">
        <Card>
          <CardHeader>
            <CardTitle className="text-base">Sales (last 7 days, paid)</CardTitle>
          </CardHeader>
          <CardContent>
            <ChartContainer config={{ total: { label: "Sales", color: "hsl(var(--chart-1))" } }} className="h-[240px] w-full">
              <BarChart data={charts.sales_by_day}>
                <CartesianGrid vertical={false} />
                <XAxis dataKey="date" tickLine={false} axisLine={false} fontSize={12} />
                <ChartTooltip content={<ChartTooltipContent />} />
                <Bar dataKey="total" fill="var(--color-total)" radius={4} />
              </BarChart>
            </ChartContainer>
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle className="text-base">Orders by status</CardTitle>
          </CardHeader>
          <CardContent>
            <ChartContainer config={{ count: { label: "Orders" } }} className="mx-auto h-[240px] w-full max-w-[280px]">
              <PieChart>
                <ChartTooltip content={<ChartTooltipContent />} />
                <Pie data={charts.orders_by_status} dataKey="count" nameKey="status" innerRadius={50}>
                  {charts.orders_by_status.map((entry) => (
                    <Cell key={entry.status} fill={STATUS_COLORS[entry.status] ?? "#888"} />
                  ))}
                </Pie>
              </PieChart>
            </ChartContainer>
          </CardContent>
        </Card>
      </div>

      <Card>
        <CardHeader>
          <CardTitle className="text-base">Recent orders</CardTitle>
        </CardHeader>
        <CardContent>
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Order #</TableHead>
                <TableHead>Status</TableHead>
                <TableHead>Customer</TableHead>
                <TableHead>Total</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {charts.recent_orders.map((o) => (
                <TableRow key={o.order_number}>
                  <TableCell className="font-mono text-sm">{o.order_number}</TableCell>
                  <TableCell>{o.status}</TableCell>
                  <TableCell>{o.customer_email}</TableCell>
                  <TableCell>₱{o.total}</TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </CardContent>
      </Card>
    </div>
  )
}