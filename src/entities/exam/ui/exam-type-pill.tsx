import type { ExamResultType } from "../types/exam-types";

import { resultTypeLabels } from "../constants/exam-labels";

import { ExamPill } from "./exam-pill";

type ExamTypePillProps = {
  type: ExamResultType;
};

export const ExamTypePill = ({ type }: ExamTypePillProps) => {
  return <ExamPill label={resultTypeLabels[type]} tone="neutral" />;
};
