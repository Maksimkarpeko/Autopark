import { apiDelete, apiGet, apiPost } from "@/shared/api";

import type { MaintenanceRequest, MaintenanceResponse } from "../";

export function listMaintenance(vehicleId: number): Promise<MaintenanceResponse[]> {
  return apiGet<MaintenanceResponse[]>(`/vehicles/${vehicleId}/maintenance`);
}

export function addMaintenance(
  vehicleId: number,
  data: MaintenanceRequest,
): Promise<MaintenanceResponse> {
  return apiPost<MaintenanceResponse>(`/vehicles/${vehicleId}/maintenance`, data);
}

export async function deleteMaintenance(id: number): Promise<void> {
  await apiDelete(`/maintenance/${id}`);
}
