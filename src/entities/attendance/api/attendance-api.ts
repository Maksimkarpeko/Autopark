import { apiGet, apiPut } from "@/shared/api";

import type { AttendanceListResponse, AttendanceRequest } from "../";
import type { LessonKind } from "@/entities/lessons";

export function getAttendance(kind: LessonKind, lessonId: number): Promise<AttendanceListResponse> {
  return apiGet<AttendanceListResponse>(`/lessons/${kind}/${lessonId}/attendance`);
}

export function saveAttendance(
  kind: LessonKind,
  lessonId: number,
  data: AttendanceRequest,
): Promise<AttendanceListResponse> {
  return apiPut<AttendanceListResponse>(`/lessons/${kind}/${lessonId}/attendance`, data);
}
