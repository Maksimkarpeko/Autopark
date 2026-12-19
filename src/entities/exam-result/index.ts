export type {
  ExamResultListResponse,
  ExamResultOutcome,
  ExamResultRequest,
  ExamResultResponse,
} from "./types/exam-result-types";

export { getExamResults, recordExamResult, deleteExamResult } from "./api/exam-result-api";

export { useExamResultStore } from "./model/exam-result-store";
