import {apiClient, unwrap} from "@/api/client"
import type { ApiEnvelope, AuthResponse, LoginInput, PublicUser, RegisterInput} from "@/types/api"

export function login(input: LoginInput) {
    return unwrap(
        apiClient.post<ApiEnvelope<AuthResponse>>("/api/v1/auth/login", input)
    )
}

export function register(input: RegisterInput) {
    return unwrap(
      apiClient.post<ApiEnvelope<AuthResponse>>("/api/v1/auth/register", input),
    )
  }
  
  export function fetchMe() {
    return unwrap(apiClient.get<ApiEnvelope<PublicUser>>("/api/v1/auth/me"))
  }