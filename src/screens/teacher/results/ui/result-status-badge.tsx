import { Badge } from "@/shared/components";

import type { ResultStatus } from "../types/teacher-results-types";

import { teacherResultsPageText } from "../constants/teacher-results-page-text";

const resultStatusClasses: Record<ResultStatus, string> = {
  passed: "bg-emerald-100 text-emerald-800",
  failed: "bg-rose-100 text-rose-700",
  expected: "bg-slate-100 text-slate-600",
};

type ResultStatusBadgeProps = {
  status: ResultStatus;
};

export const ResultStatusBadge = ({ status }: ResultStatusBadgeProps) => {
  return (
    <Badge
      variant="secondary"
      className={`h-auto gap-1.5 px-2 py-1 font-semibold ${resultStatusClasses[status]}`}
    >
      <span className="size-1.5 rounded-full bg-current" />
      {teacherResultsPageText.results.statuses[status]}
    </Badge>
  );
};
