import type { AxiosRequestConfig } from "axios";

import { api } from "../config";

import { toApiError } from "./api-error";

const TOKEN_COOKIE = "token";
let explicitToken: string | null = null;

export function setApiToken(token: string | null): void {
  explicitToken = token;
}

export function getApiToken(): string | null {
  if (explicitToken) {
    return explicitToken;
  }
  if (typeof document === "undefined") {
    return null;
  }
  const item = document.cookie.split("; ").find((cookie) => cookie.startsWith(`${TOKEN_COOKIE}=`));
  return item ? decodeURIComponent(item.slice(TOKEN_COOKIE.length + 1)) : null;
}

type QueryParams = Record<string, string | number | boolean | null | undefined>;

export async function apiRequest<T>(config: AxiosRequestConfig, requiresAuth = true): Promise<T> {
  const token = requiresAuth ? getApiToken() : null;
  try {
    const response = await api.request<T>({
      ...config,
      headers: {
        ...config.headers,
        ...(token ? { Authorization: `Bearer ${token}` } : {}),
      },
    });
    return response.data;
  } catch (error) {
    throw toApiError(error);
  }
}

export function apiGet<T>(url: string, params?: QueryParams, requiresAuth = true) {
  return apiRequest<T>({ method: "GET", url, params }, requiresAuth);
}

export function apiPost<T>(url: string, data?: unknown, requiresAuth = true) {
  return apiRequest<T>({ method: "POST", url, data }, requiresAuth);
}

export function apiPut<T>(url: string, data?: unknown, requiresAuth = true) {
  return apiRequest<T>({ method: "PUT", url, data }, requiresAuth);
}

export function apiDelete<T = void>(url: string, requiresAuth = true) {
  return apiRequest<T>({ method: "DELETE", url }, requiresAuth);
}
