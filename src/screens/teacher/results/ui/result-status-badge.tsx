import { StatusBadge } from "@/shared/components";

import type { ResultStatus } from "../types/teacher-results-types";

import { teacherResultsPageText } from "../constants/teacher-results-page-text";

const tones = {
  passed: "success",
  failed: "danger",
  expected: "default",
} as const;

type ResultStatusBadgeProps = {
  status: ResultStatus;
};

export const ResultStatusBadge = ({ status }: ResultStatusBadgeProps) => {
  return (
    <StatusBadge tone={tones[status]} dot>
      {teacherResultsPageText.results.statuses[status]}
    </StatusBadge>
  );
};
