import { apiGet, apiPost, setApiToken } from "@/shared/api";

import type { AuthResponse, LoginRequest, RegisterRequest } from "../";
import type { UserInfo } from "@/entities/user";

export async function register(data: RegisterRequest): Promise<AuthResponse> {
  const response = await apiPost<AuthResponse>("/auth/register", data, false);
  setApiToken(response.token);
  return response;
}

export async function login(data: LoginRequest): Promise<AuthResponse> {
  const response = await apiPost<AuthResponse>("/auth/login", data, false);
  setApiToken(response.token);
  return response;
}

export function getMe(): Promise<UserInfo> {
  return apiGet<UserInfo>("/auth/me");
}

export async function logout(): Promise<void> {
  try {
    await apiPost<void>("/auth/logout");
  } finally {
    setApiToken(null);
  }
}
