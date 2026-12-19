import { apiDelete, apiGet, apiPost, apiPut } from "@/shared/api";

import type { ContractRequest, ContractResponse } from "../";

export function listStudentContracts(studentId: number): Promise<ContractResponse[]> {
  return apiGet<ContractResponse[]>(`/students/${studentId}/contracts`);
}

export function addContract(studentId: number, data: ContractRequest): Promise<ContractResponse> {
  return apiPost<ContractResponse>(`/students/${studentId}/contracts`, data);
}

export function getContract(id: number): Promise<ContractResponse> {
  return apiGet<ContractResponse>(`/contracts/${id}`);
}

export function updateContract(id: number, data: ContractRequest): Promise<ContractResponse> {
  return apiPut<ContractResponse>(`/contracts/${id}`, data);
}

export async function terminateContract(id: number): Promise<void> {
  await apiDelete(`/contracts/${id}`);
}
