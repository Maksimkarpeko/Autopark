import { CircleCheck, Hourglass } from "lucide-react";

import type { ExamResultStatus } from "../types/exam-types";

import { resultStatusMeta } from "../constants/exam-labels";

import { ExamPill } from "./exam-pill";

type ExamResultPillProps = {
  status: ExamResultStatus;
};

export const ExamResultPill = ({ status }: ExamResultPillProps) => {
  const meta = resultStatusMeta[status];

  return (
    <ExamPill
      label={meta.label}
      tone={meta.tone}
      marker={status === "passed" ? CircleCheck : Hourglass}
    />
  );
};
