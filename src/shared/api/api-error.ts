import axios from "axios";

import type { AxiosError } from "axios";

export class ApiError extends Error {
  readonly status: number;
  readonly code: string;

  constructor(status: number, code: string, message: string) {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.code = code;
  }
}

type ApiErrorBody = {
  error?: { code?: string; message?: string };
};

export function toApiError(error: unknown): ApiError {
  if (error instanceof ApiError) {
    return error;
  }

  if (axios.isAxiosError(error)) {
    const axiosError = error as AxiosError<ApiErrorBody>;
    const detail = axiosError.response?.data?.error;

    if (detail) {
      return new ApiError(
        axiosError.response?.status ?? 0,
        detail.code ?? "API_ERROR",
        detail.message ?? "Ошибка запроса",
      );
    }
    if (axiosError.code === "ECONNABORTED") {
      return new ApiError(0, "TIMEOUT", "Время ожидания ответа истекло");
    }
    if (!axiosError.response) {
      return new ApiError(0, "NETWORK_ERROR", "Не удалось связаться с сервером");
    }
    return new ApiError(axiosError.response.status, "HTTP_ERROR", axiosError.message);
  }

  return new ApiError(
    0,
    "UNKNOWN_ERROR",
    error instanceof Error ? error.message : "Неизвестная ошибка",
  );
}

export function isApiError(error: unknown): error is ApiError {
  return error instanceof ApiError;
}

export function getErrorMessage(error: unknown): string {
  return toApiError(error).message;
}
