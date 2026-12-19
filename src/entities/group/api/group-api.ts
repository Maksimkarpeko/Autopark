import { apiDelete, apiGet, apiPost, apiPut } from "@/shared/api";

import type { GroupPage, GroupRequest, GroupResponse } from "../";
import type { StudentPage } from "@/entities/student";

export function listGroups(
  params: {
    search?: string;
    status?: string;
    teacherId?: number;
    page?: number;
    pageSize?: number;
  } = {},
): Promise<GroupPage> {
  return apiGet<GroupPage>("/groups", params);
}

export function getGroup(id: number): Promise<GroupResponse> {
  return apiGet<GroupResponse>(`/groups/${id}`);
}

export function getGroupStudents(
  id: number,
  page?: number,
  pageSize?: number,
): Promise<StudentPage> {
  return apiGet<StudentPage>(`/groups/${id}/students`, { page, pageSize });
}

export function createGroup(data: GroupRequest): Promise<GroupResponse> {
  return apiPost<GroupResponse>("/groups", data);
}

export function updateGroup(id: number, data: GroupRequest): Promise<GroupResponse> {
  return apiPut<GroupResponse>(`/groups/${id}`, data);
}

export async function deleteGroup(id: number): Promise<void> {
  await apiDelete(`/groups/${id}`);
}
