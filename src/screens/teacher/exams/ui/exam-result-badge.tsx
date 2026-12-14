import { StatusBadge } from "@/shared/components";

import type { ExamStudentStatus } from "../types/teacher-exams-types";

import { teacherExamsPageText } from "../constants/teacher-exams-page-text";

const tones = {
  passed: "success",
  failed: "danger",
  expected: "default",
  absent: "default",
} as const;

type ExamResultBadgeProps = {
  status: ExamStudentStatus;
};

export const ExamResultBadge = ({ status }: ExamResultBadgeProps) => {
  return (
    <StatusBadge tone={tones[status]} dot>
      {teacherExamsPageText.table.results[status]}
    </StatusBadge>
  );
};
