import { apiDelete, apiGet, apiPost, apiPut } from "@/shared/api";

import type {
  ResultListQuery,
  ResultListResponse,
  ResultRequest,
  ResultResponse,
  ResultsResponse,
} from "../";

export function getMyResults(
  type?: "all" | "theory" | "practice" | "exam",
): Promise<ResultsResponse> {
  return apiGet<ResultsResponse>("/students/me/results", { type });
}

export function listResults(params: Partial<ResultListQuery> = {}): Promise<ResultListResponse> {
  return apiGet<ResultListResponse>("/results", params);
}

export function createResult(data: ResultRequest): Promise<ResultResponse> {
  return apiPost<ResultResponse>("/results", data);
}

export function updateResult(id: number, data: ResultRequest): Promise<ResultResponse> {
  return apiPut<ResultResponse>(`/results/${id}`, data);
}

export async function deleteResult(id: number): Promise<void> {
  await apiDelete(`/results/${id}`);
}
