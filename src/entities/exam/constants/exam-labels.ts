import type {
  ExamAccessStatus,
  ExamPillTone,
  ExamResultStatus,
  ExamResultType,
} from "../types/exam-types";

type StatusMeta = {
  label: string;
  tone: ExamPillTone;
};

export const accessStatusMeta: Record<ExamAccessStatus, StatusMeta> = {
  expected: { label: "Ожидается", tone: "amber" },
  expectedApproval: { label: "Ожидается допуск", tone: "blue" },
};

export const resultStatusMeta: Record<ExamResultStatus, StatusMeta> = {
  passed: { label: "Сдан", tone: "emerald" },
  expected: { label: "Ожидается", tone: "amber" },
};

export const resultTypeLabels: Record<ExamResultType, string> = {
  theory: "Теория",
  practice: "Практика",
  exam: "Экзамен",
};

export const examResultsFilters: { id: ExamResultType | "all"; label: string }[] = [
  { id: "all", label: "Все результаты" },
  { id: "theory", label: "Теоретические занятия" },
  { id: "practice", label: "Практические занятия" },
  { id: "exam", label: "Экзамены" },
];
