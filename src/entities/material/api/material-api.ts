import { apiGet, apiPost, apiPut } from "@/shared/api";

import type {
  MaterialListQuery,
  MaterialPage,
  MaterialReportResponse,
  MaterialRequest,
  MaterialResponse,
} from "../";

export function listMaterials(params: Partial<MaterialListQuery> = {}): Promise<MaterialPage> {
  return apiGet<MaterialPage>("/materials", params);
}

export function getMaterial(id: number): Promise<MaterialResponse> {
  return apiGet<MaterialResponse>(`/materials/${id}`);
}

export function createMaterial(data: MaterialRequest): Promise<MaterialResponse> {
  return apiPost<MaterialResponse>("/materials", data);
}

export function updateMaterial(id: number, data: MaterialRequest): Promise<MaterialResponse> {
  return apiPut<MaterialResponse>(`/materials/${id}`, data);
}

export function getMaterialsReport(from?: string, to?: string): Promise<MaterialReportResponse> {
  return apiGet<MaterialReportResponse>("/materials/report", { from, to });
}
