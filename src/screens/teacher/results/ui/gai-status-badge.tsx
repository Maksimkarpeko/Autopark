import type { GaiStatus } from "../types/teacher-results-types";

import { teacherResultsPageText } from "../constants/teacher-results-page-text";

const gaiStatusClasses: Record<GaiStatus, string> = {
  confirmed: "text-emerald-700",
  needsExam: "text-rose-700",
  pending: "text-slate-500",
};

type GaiStatusBadgeProps = {
  status: GaiStatus;
};

export const GaiStatusBadge = ({ status }: GaiStatusBadgeProps) => {
  return (
    <span className={`flex items-center gap-1.5 text-xs ${gaiStatusClasses[status]}`}>
      <span className="size-1.5 rounded-full bg-current" />
      {teacherResultsPageText.results.gai[status]}
    </span>
  );
};
