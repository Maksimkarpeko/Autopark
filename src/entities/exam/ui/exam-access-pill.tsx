import type { ExamAccessStatus } from "../types/exam-types";

import { accessStatusMeta } from "../constants/exam-labels";

import { ExamPill } from "./exam-pill";

type ExamAccessPillProps = {
  status: ExamAccessStatus;
};

export const ExamAccessPill = ({ status }: ExamAccessPillProps) => {
  const meta = accessStatusMeta[status];

  return <ExamPill label={meta.label} tone={meta.tone} marker="dot" />;
};
