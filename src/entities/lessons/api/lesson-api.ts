import { apiGet, apiPost, apiPut } from "@/shared/api";

import type {
  LessonKind,
  LessonListQuery,
  LessonListResponse,
  LessonRequest,
  RescheduleRequest,
  StaffLessonResponse,
  WorkloadResponse,
} from "../";

export function listLessons(params: Partial<LessonListQuery> = {}): Promise<LessonListResponse> {
  return apiGet<LessonListResponse>("/lessons", params);
}

export function getWorkload(from?: string, to?: string): Promise<WorkloadResponse> {
  return apiGet<WorkloadResponse>("/lessons/workload", { from, to });
}

export function getLesson(kind: LessonKind, id: number): Promise<StaffLessonResponse> {
  return apiGet<StaffLessonResponse>(`/lessons/${kind}/${id}`);
}

export function createLesson(kind: LessonKind, data: LessonRequest): Promise<StaffLessonResponse> {
  return apiPost<StaffLessonResponse>(`/lessons/${kind}`, data);
}

export function updateLesson(
  kind: LessonKind,
  id: number,
  data: LessonRequest,
): Promise<StaffLessonResponse> {
  return apiPut<StaffLessonResponse>(`/lessons/${kind}/${id}`, data);
}

export function rescheduleLesson(
  kind: LessonKind,
  id: number,
  data: RescheduleRequest,
): Promise<StaffLessonResponse> {
  return apiPut<StaffLessonResponse>(`/lessons/${kind}/${id}/reschedule`, data);
}

export function cancelLesson(kind: LessonKind, id: number): Promise<StaffLessonResponse> {
  return apiPost<StaffLessonResponse>(`/lessons/${kind}/${id}/cancel`);
}
