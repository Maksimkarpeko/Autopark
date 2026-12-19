import { apiDelete, apiGet, apiPost, apiPut } from "@/shared/api";

import type { AccountRequest } from "../";
import type {
  AssignmentRequest,
  CreateEmployeeRequest,
  EmployeeListResponse,
  EmployeeRequest,
  EmployeeResponse,
  StaffListQuery,
  StructureResponse,
} from "../";

export function listEmployees(params: Partial<StaffListQuery> = {}): Promise<EmployeeListResponse> {
  return apiGet<EmployeeListResponse>("/employees", params);
}

export function getStructure(): Promise<StructureResponse> {
  return apiGet<StructureResponse>("/employees/structure");
}

export function createEmployee(data: CreateEmployeeRequest): Promise<EmployeeResponse> {
  return apiPost<EmployeeResponse>("/employees", data);
}

export function getEmployee(id: number): Promise<EmployeeResponse> {
  return apiGet<EmployeeResponse>(`/employees/${id}`);
}

export function updateEmployee(id: number, data: EmployeeRequest): Promise<EmployeeResponse> {
  return apiPut<EmployeeResponse>(`/employees/${id}`, data);
}

export function changeAssignment(id: number, data: AssignmentRequest): Promise<EmployeeResponse> {
  return apiPut<EmployeeResponse>(`/employees/${id}/assignment`, data);
}

export function createEmployeeAccount(id: number, data: AccountRequest): Promise<EmployeeResponse> {
  return apiPost<EmployeeResponse>(`/employees/${id}/account`, data);
}

export async function deleteEmployee(id: number): Promise<void> {
  await apiDelete(`/employees/${id}`);
}
