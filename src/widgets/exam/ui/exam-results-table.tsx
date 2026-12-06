import { ClipboardCheck, Lock } from "lucide-react";

import { ExamResultRow } from "@/entities/exam";
import { Card, CardContent, CardFooter, CardHeader, CardTitle } from "@/shared/components";

import type { ExamResult, ExamResultsSummary } from "@/entities/exam";
import type { PropsWithChildren } from "react";

type ExamResultsTableProps = {
  results: ExamResult[];
  summary: ExamResultsSummary;
  summaryLabels: { passed: string; pending: string; total: string };
  columnLabels: { date: string; type: string; title: string; result: string; comment: string };
  title: string;
  signatureNote: string;
  updatedAt: string;
};

export const ExamResultsTable = ({
  children,
  columnLabels,
  results,
  signatureNote,
  summary,
  summaryLabels,
  title,
  updatedAt,
}: PropsWithChildren<ExamResultsTableProps>) => {
  return (
    <Card>
      <CardHeader className="grid-cols-[1fr_auto] items-center">
        <CardTitle className="flex items-center gap-2 text-sm font-semibold text-slate-900">
          <ClipboardCheck size={16} className="text-emerald-700" />
          {title}
        </CardTitle>

        <div className="flex flex-wrap items-center gap-3 text-xs text-slate-500">
          <span>
            {summaryLabels.total}: <b className="font-semibold text-slate-900">{summary.total}</b>
          </span>
          <span className="text-slate-300">|</span>
          <span>
            {summaryLabels.passed}:{" "}
            <b className="font-semibold text-emerald-700">{summary.passed}</b>
          </span>
          <span className="text-slate-300">|</span>
          <span>
            {summaryLabels.pending}:{" "}
            <b className="font-semibold text-slate-900">{summary.pending}</b>
          </span>
        </div>
      </CardHeader>

      <CardContent className="space-y-3 px-0 pb-0">
        <div className="px-4">{children}</div>

        <div className="overflow-x-auto">
          <table className="w-full min-w-175 border-collapse text-left">
            <thead>
              <tr className="bg-slate-50">
                <th className="px-4 py-2.5 text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
                  {columnLabels.date}
                </th>
                <th className="px-4 py-2.5 text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
                  {columnLabels.type}
                </th>
                <th className="px-4 py-2.5 text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
                  {columnLabels.title}
                </th>
                <th className="px-4 py-2.5 text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
                  {columnLabels.result}
                </th>
                <th className="px-4 py-2.5 text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
                  {columnLabels.comment}
                </th>
              </tr>
            </thead>
            <tbody>
              {results.map((result) => (
                <ExamResultRow key={result.id} result={result} />
              ))}
            </tbody>
          </table>
        </div>
      </CardContent>

      <CardFooter className="flex-wrap items-center justify-between gap-2 text-xs text-slate-500">
        <div className="flex items-center gap-2">
          <Lock size={13} className="shrink-0" />
          {signatureNote}
        </div>
        <span>{updatedAt}</span>
      </CardFooter>
    </Card>
  );
};
