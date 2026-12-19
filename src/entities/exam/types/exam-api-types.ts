import type { ExamResultResponse } from "@/entities/exam-result";

export type ExamKind = "internal_theory" | "internal_practical" | "gai";
export type ExamStatus = "planned" | "done" | "cancelled";
export type ExamAdmissionStatus =
  | "scheduled"
  | "awaiting_admission"
  | "admitted"
  | "passed"
  | "failed"
  | "cancelled";

/** Экзамен группы + последняя попытка конкретного учащегося. */
export type ExamResponse = {
  id: number;
  kind: ExamKind;
  title: string;
  shortTitle: string;
  summary: string | null;
  description: string | null;
  stage: string | null;
  session: string | null;
  date: string;
  startTime: string;
  location: string | null;
  locationNote: string | null;
  questionsCount: number | null;
  maxErrors: number | null;
  arrivalMinutes: number;
  commissionChair: string | null;
  notice: string | null;
  status: ExamStatus;
  admission: ExamAdmissionStatus;
  attempt: number | null;
  score: string | null;
  resultComment: string | null;
};

export type NextExamResponse = {
  /** null — ближайших экзаменов нет. */
  exam: ExamResponse | null;
};

export type ExamsResponse = {
  admissionConfirmed: boolean;
  items: ExamResponse[];
};

export type ExamListQuery = {
  groupId: number;
  kind: ExamKind | "";
  status: ExamStatus | "";
  from: string;
  to: string;
  page: number;
  pageSize: number;
};

/** POST/PUT /exams — администратор организует экзамен. */
export type ExamRequest = {
  groupId: number;
  kind: ExamKind;
  title: string;
  shortTitle: string;
  summary: string;
  description: string;
  stage: string;
  session: string;
  date: string;
  startTime: string;
  location: string;
  locationNote: string;
  questionsCount: number | null;
  maxErrors: number | null;
  arrivalMinutes: number;
  commissionChair: string;
  notice: string;
  status: ExamStatus;
};

export type StaffExamResponse = {
  id: number;
  groupId: number;
  groupName: string;
  studentsCount: number;
  kind: ExamKind;
  title: string;
  shortTitle: string;
  summary: string | null;
  description: string | null;
  stage: string | null;
  session: string | null;
  date: string;
  startTime: string;
  location: string | null;
  locationNote: string | null;
  questionsCount: number | null;
  maxErrors: number | null;
  arrivalMinutes: number;
  commissionChair: string | null;
  notice: string | null;
  status: ExamStatus;
  resultsCount: number;
};

export type ExamDetailResponse = {
  exam: StaffExamResponse;
  results: ExamResultResponse[];
};

export type ExamListResponse = {
  items: StaffExamResponse[];
  total: number;
  page: number;
  pageSize: number;
};
