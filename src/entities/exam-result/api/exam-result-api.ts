import { apiDelete, apiGet, apiPost } from "@/shared/api";

import type { ExamResultListResponse, ExamResultRequest, ExamResultResponse } from "../";

export function getExamResults(examId: number): Promise<ExamResultListResponse> {
  return apiGet<ExamResultListResponse>(`/exams/${examId}/results`);
}

export function recordExamResult(
  examId: number,
  data: ExamResultRequest,
): Promise<ExamResultResponse> {
  return apiPost<ExamResultResponse>(`/exams/${examId}/results`, data);
}

export async function deleteExamResult(id: number): Promise<void> {
  await apiDelete(`/exam-results/${id}`);
}
