import { apiDelete, apiGet, apiPost, apiPut } from "@/shared/api";

import type {
  VehicleListQuery,
  VehiclePage,
  VehicleRequest,
  VehicleResponse,
  VehicleStatusRequest,
  VehicleUtilizationResponse,
} from "../";

export function listVehicles(params: Partial<VehicleListQuery> = {}): Promise<VehiclePage> {
  return apiGet<VehiclePage>("/vehicles", params);
}

export function getVehicle(id: number): Promise<VehicleResponse> {
  return apiGet<VehicleResponse>(`/vehicles/${id}`);
}

export function createVehicle(data: VehicleRequest): Promise<VehicleResponse> {
  return apiPost<VehicleResponse>("/vehicles", data);
}

export function updateVehicle(id: number, data: VehicleRequest): Promise<VehicleResponse> {
  return apiPut<VehicleResponse>(`/vehicles/${id}`, data);
}

export function setVehicleStatus(id: number, data: VehicleStatusRequest): Promise<VehicleResponse> {
  return apiPut<VehicleResponse>(`/vehicles/${id}/status`, data);
}

export async function retireVehicle(id: number): Promise<void> {
  await apiDelete(`/vehicles/${id}`);
}

export function getUtilization(from?: string, to?: string): Promise<VehicleUtilizationResponse> {
  return apiGet<VehicleUtilizationResponse>("/vehicles/utilization", { from, to });
}
