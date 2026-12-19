import { apiGet, apiPost, apiPut } from "@/shared/api";

import type {
  ExamDetailResponse,
  ExamListQuery,
  ExamListResponse,
  ExamRequest,
  ExamsResponse,
  NextExamResponse,
  StaffExamResponse,
} from "../";

export function getMyExams(): Promise<ExamsResponse> {
  return apiGet<ExamsResponse>("/students/me/exams");
}

export function getNextExam(): Promise<NextExamResponse> {
  return apiGet<NextExamResponse>("/students/me/exams/next");
}

export function listExams(params: Partial<ExamListQuery> = {}): Promise<ExamListResponse> {
  return apiGet<ExamListResponse>("/exams", params);
}

export function getExam(id: number): Promise<ExamDetailResponse> {
  return apiGet<ExamDetailResponse>(`/exams/${id}`);
}

export function createExam(data: ExamRequest): Promise<StaffExamResponse> {
  return apiPost<StaffExamResponse>("/exams", data);
}

export function updateExam(id: number, data: ExamRequest): Promise<StaffExamResponse> {
  return apiPut<StaffExamResponse>(`/exams/${id}`, data);
}

export function cancelExam(id: number): Promise<StaffExamResponse> {
  return apiPost<StaffExamResponse>(`/exams/${id}/cancel`);
}
