import { useState, type ReactNode } from "react"
import { useQuery } from "@tanstack/react-query"
import {
  Bar,
  BarChart,
  CartesianGrid,
  Cell,
  XAxis,
  YAxis,
} from "recharts"
import {
  CircleDollarSign,
  PackageX,
  TrendingUp,
  Users,
} from "lucide-react"

import { Badge } from "@workspace/ui/components/badge"
import { Button } from "@workspace/ui/components/button"
import { Card, CardContent, CardHeader, CardTitle } from "@workspace/ui/components/card"
import {
  ChartContainer,
  ChartTooltip,
  ChartTooltipContent,
} from "@workspace/ui/components/chart"
import { Skeleton } from "@workspace/ui/components/skeleton"
import {
  fetchDashboardCharts,
  fetchDashboardStats,
  fetchPrestigeTrend,
  type PrestigePeriod,
} from "@/api/dashboard"

const PRODUCT_COLORS = [
  "hsl(var(--chart-1))",
  "hsl(var(--chart-2))",
  "hsl(var(--chart-3))",
  "hsl(var(--chart-4))",
  "hsl(var(--chart-5))",
  "#8b5cf6",
  "#6366f1",
  "#14b8a6",
]

function formatMoney(value: string) {
  const num = parseFloat(value)
  if (Number.isNaN(num)) return value
  return num.toLocaleString(undefined, {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  })
}

type StatCardProps = {
  label: string
  value: string
  hint: string
  icon: ReactNode
}

function StatCard({ label, value, hint, icon }: StatCardProps) {
  return (
    <Card className="border-border/60 shadow-sm">
      <CardContent>
        <div className="flex items-start justify-between gap-3">
          <div className="space-y-2">
            <p className="text-muted-foreground text-sm font-medium">{label}</p>
            <p className="text-3xl font-semibold tracking-tight">{value}</p>
            <p className="text-muted-foreground text-xs">{hint}</p>
          </div>
          <div className="bg-primary/10 text-primary flex size-10 shrink-0 items-center justify-center rounded-xl">
            {icon}
          </div>
        </div>
      </CardContent>
    </Card>
  )
}

export function DashboardPage() {
  const [prestigePeriod, setPrestigePeriod] = useState<PrestigePeriod>("weekly")

  const statsQuery = useQuery({
    queryKey: ["admin", "dashboard", "stats"],
    queryFn: fetchDashboardStats,
  })
  const chartsQuery = useQuery({
    queryKey: ["admin", "dashboard", "charts"],
    queryFn: fetchDashboardCharts,
  })
  const prestigeQuery = useQuery({
    queryKey: ["admin", "dashboard", "prestige-trend", prestigePeriod],
    queryFn: () => fetchPrestigeTrend(prestigePeriod),
  })

  if (statsQuery.isLoading || chartsQuery.isLoading) {
    return (
      <div className="space-y-6">
        <Skeleton className="h-10 w-48" />
        <div className="grid gap-4 lg:grid-cols-3">
          <Skeleton className="h-32" />
          <Skeleton className="h-32" />
          <Skeleton className="h-32" />
        </div>
        <div className="grid gap-6 lg:grid-cols-2">
          <Skeleton className="h-80" />
          <Skeleton className="h-80" />
        </div>
      </div>
    )
  }

  const stats = statsQuery.data
  const charts = chartsQuery.data
  if (!stats || !charts) return null

  const productSales = charts.sales_by_product.map((row) => ({
    ...row,
    total_num: parseFloat(row.total) || 0,
  }))
  const prestigeData = prestigeQuery.data ?? []
  const prestigeTotal = prestigeData.reduce((sum, p) => sum + p.count, 0)

  return (
    <div className="space-y-8">
      <div className="flex flex-wrap items-end justify-between gap-4">
        <div>
          <h1 className="text-2xl font-semibold">Dashboard</h1>
          <p className="text-muted-foreground text-sm">
            Store performance at a glance
          </p>
        </div>
        <Badge variant="secondary">{stats.active_prestige} active prestige</Badge>
      </div>

      <div className="grid gap-4 lg:grid-cols-3">
        <StatCard
          label="Total Sales"
          value={`₱${formatMoney(stats.total_sales)}`}
          hint="Revenue from completed payments"
          icon={<CircleDollarSign className="size-5" />}
        />
        <StatCard
          label="Expected Sales"
          value={`₱${formatMoney(stats.expected_sales)}`}
          hint="If all remaining stock sold at list price"
          icon={<TrendingUp className="size-5" />}
        />
        <StatCard
          label="Cancelled Orders"
          value={String(stats.cancelled_orders)}
          hint={`${stats.pending_orders} pending · ${stats.total_orders} total orders`}
          icon={<PackageX className="size-5" />}
        />
      </div>

      <div className="grid gap-6 lg:grid-cols-5">
        <Card className="border-border/60 shadow-sm lg:col-span-3">
          <CardHeader className="flex flex-row items-center justify-between gap-4 pb-2">
            <div>
              <CardTitle className="text-base">Sales Overview</CardTitle>
              <p className="text-muted-foreground text-sm">
                Top products by paid revenue
              </p>
            </div>
          </CardHeader>
          <CardContent>
            {productSales.length === 0 ? (
              <p className="text-muted-foreground flex h-[280px] items-center justify-center text-sm">
                No paid orders yet.
              </p>
            ) : (
              <ChartContainer
                config={{
                  total_num: { label: "Sales", color: "hsl(var(--chart-1))" },
                }}
                className="h-[280px] w-full"
              >
                <BarChart
                  data={productSales}
                  layout="vertical"
                  margin={{ left: 8, right: 16 }}
                >
                  <CartesianGrid horizontal={false} strokeDasharray="3 3" />
                  <XAxis
                    type="number"
                    tickLine={false}
                    axisLine={false}
                    fontSize={12}
                    tickFormatter={(v) => `₱${v}`}
                  />
                  <YAxis
                    type="category"
                    dataKey="product_name"
                    tickLine={false}
                    axisLine={false}
                    width={120}
                    fontSize={12}
                  />
                  <ChartTooltip
                    content={
                      <ChartTooltipContent
                        formatter={(value, _name, item) => (
                          <span>
                            ₱{formatMoney(String(value))} · {item.payload.quantity}{" "}
                            sold
                          </span>
                        )}
                      />
                    }
                  />
                  <Bar dataKey="total_num" radius={[0, 6, 6, 0]} barSize={28}>
                    {productSales.map((entry, index) => (
                      <Cell
                        key={entry.product_name}
                        fill={PRODUCT_COLORS[index % PRODUCT_COLORS.length]}
                      />
                    ))}
                  </Bar>
                </BarChart>
              </ChartContainer>
            )}
          </CardContent>
        </Card>

        <Card className="border-border/60 shadow-sm lg:col-span-2">
          <CardHeader className="flex flex-row items-start justify-between gap-4 pb-2">
            <div>
              <CardTitle className="text-base">Prestige Users</CardTitle>
              <p className="text-muted-foreground text-sm">
                {prestigeTotal} granted in selected period
              </p>
            </div>
            <div className="flex gap-1">
              {(["weekly", "monthly"] as const).map((period) => (
                <Button
                  key={period}
                  size="sm"
                  variant={prestigePeriod === period ? "default" : "outline"}
                  onClick={() => setPrestigePeriod(period)}
                >
                  {period === "weekly" ? "Weekly" : "Monthly"}
                </Button>
              ))}
            </div>
          </CardHeader>
          <CardContent>
            {prestigeQuery.isLoading ? (
              <Skeleton className="h-[280px] w-full" />
            ) : prestigeData.length === 0 ? (
              <div className="flex h-[280px] flex-col items-center justify-center gap-2 text-center">
                <Users className="text-muted-foreground size-8" />
                <p className="text-muted-foreground text-sm">
                  No prestige grants in this period.
                </p>
              </div>
            ) : (
              <ChartContainer
                config={{
                  count: { label: "Users", color: "hsl(var(--chart-2))" },
                }}
                className="h-[280px] w-full"
              >
                <BarChart data={prestigeData}>
                  <CartesianGrid vertical={false} strokeDasharray="3 3" />
                  <XAxis
                    dataKey="label"
                    tickLine={false}
                    axisLine={false}
                    fontSize={12}
                  />
                  <YAxis
                    allowDecimals={false}
                    tickLine={false}
                    axisLine={false}
                    fontSize={12}
                    width={28}
                  />
                  <ChartTooltip content={<ChartTooltipContent />} />
                  <Bar
                    dataKey="count"
                    fill="hsl(var(--chart-2))"
                    radius={[6, 6, 0, 0]}
                    maxBarSize={48}
                  />
                </BarChart>
              </ChartContainer>
            )}
          </CardContent>
        </Card>
      </div>
    </div>
  )
}
