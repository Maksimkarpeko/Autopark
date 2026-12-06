import { cn } from "cn";

import type { ExamResult } from "../types/exam-types";

import { ExamResultPill } from "./exam-result-pill";
import { ExamTypePill } from "./exam-type-pill";

type ExamResultRowProps = {
  result: ExamResult;
};

export const ExamResultRow = ({ result }: ExamResultRowProps) => {
  const isPending = result.status === "expected";

  return (
    <tr className="border-t align-top">
      <td className="px-4 py-3 text-xs font-semibold text-slate-900 whitespace-nowrap">
        {result.date}
      </td>

      <td className="px-4 py-3">
        <ExamTypePill type={result.type} />
      </td>

      <td className="px-4 py-3">
        <p className="text-sm font-medium text-slate-900">{result.title}</p>
        <p className="mt-1 text-xs text-slate-500">{result.topic}</p>
      </td>

      <td className="px-4 py-3">
        <ExamResultPill status={result.status} />
      </td>

      <td className="px-4 py-3">
        <div className="flex flex-wrap items-baseline gap-1.5">
          {result.score ? (
            <span className="text-xs font-semibold text-slate-900">{result.score}</span>
          ) : null}
          <span className={cn("text-xs text-slate-500", isPending && "italic")}>
            {result.comment}
          </span>
        </div>
      </td>
    </tr>
  );
};
