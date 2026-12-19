import { apiGet } from "@/shared/api";

import type { ScheduleLessonType, ScheduleResponse, ScheduleSummary, ScheduleTab } from "../";
import type { LessonKind, LessonResponse } from "@/entities/lessons";

export function getScheduleSummary(): Promise<ScheduleSummary> {
  return apiGet<ScheduleSummary>("/students/me/schedule/summary");
}

export function getSchedule(
  tab?: ScheduleTab,
  type?: ScheduleLessonType,
): Promise<ScheduleResponse> {
  return apiGet<ScheduleResponse>("/students/me/schedule", { tab, type });
}

export function getStudentLesson(kind: LessonKind, id: number): Promise<LessonResponse> {
  return apiGet<LessonResponse>(`/students/me/lessons/${kind}/${id}`);
}
