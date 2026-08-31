import axios, { type AxiosError } from "axios"

import type { ApiEnvelope } from "@/types/api"

const baseUrl = import.meta.env.VITE_API_URL ?? ""

export const apiClient = axios.create({
  baseURL: baseUrl,
  headers: { "Content-Type": "application/json" },
})

export class ApiError extends Error {
  status: number
  errors: Record<string, string[]> | null

  constructor(
    message: string,
    status: number,
    errors: Record<string, string[]> | null
  ) {
    super(message)
    this.name = "ApiError"
    this.status = status
    this.errors = errors
  }
}

export async function unwrap<T>(
  promise: Promise<{ data: ApiEnvelope<T> }>
): Promise<T> {
  try {
    const { data } = await promise
    if (!data.success) {
      throw new ApiError(data.message, 400, data.errors)
    }
    return data.data
  } catch (err) {
    if (err instanceof ApiError) throw err
    const axiosErr = err as AxiosError<ApiEnvelope<unknown>>
    const body = axiosErr.response?.data
    throw new ApiError(
      body?.message ?? axiosErr.message ?? "Request failed",
      axiosErr.response?.status ?? 500,
      body?.errors ?? null
    )
  }
}
