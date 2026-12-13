import { CheckCircle2, CircleAlert, Hourglass, XCircle } from "lucide-react";

import type { ExamGaiStatus } from "../types/teacher-exams-types";

import { teacherExamsPageText } from "../constants/teacher-exams-page-text";

const gaiConfig: Record<ExamGaiStatus, { icon: typeof CheckCircle2; className: string }> = {
  admitted: { icon: CheckCircle2, className: "text-emerald-700" },
  retake: { icon: XCircle, className: "text-rose-700" },
  inProgress: { icon: Hourglass, className: "text-slate-500" },
  reserve: { icon: CircleAlert, className: "text-slate-500" },
};

type ExamGaiBadgeProps = {
  status: ExamGaiStatus;
};

export const ExamGaiBadge = ({ status }: ExamGaiBadgeProps) => {
  const config = gaiConfig[status];
  const Icon = config.icon;

  return (
    <span className={`flex items-center gap-1 text-xs ${config.className}`}>
      <Icon size={13} />
      {teacherExamsPageText.table.gai[status]}
    </span>
  );
};
