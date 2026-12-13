import { Badge } from "@/shared/components";

import type { ExamStudentStatus } from "../types/teacher-exams-types";

import { teacherExamsPageText } from "../constants/teacher-exams-page-text";

const resultClasses: Record<ExamStudentStatus, string> = {
  passed: "bg-emerald-100 text-emerald-800",
  failed: "bg-rose-100 text-rose-700",
  expected: "bg-slate-100 text-slate-600",
  absent: "bg-slate-100 text-slate-500",
};

type ExamResultBadgeProps = {
  status: ExamStudentStatus;
};

export const ExamResultBadge = ({ status }: ExamResultBadgeProps) => {
  return (
    <Badge
      variant="secondary"
      className={`h-auto gap-1.5 px-2 py-1 font-semibold ${resultClasses[status]}`}
    >
      <span className="size-1.5 rounded-full bg-current" />
      {teacherExamsPageText.table.results[status]}
    </Badge>
  );
};
