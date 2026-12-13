import { Badge, Button, Card, CardContent, CardHeader, CardTitle } from "@/shared/components";

import type { ExamRegistryRow, ExamResultStatus } from "../types/instructor-results-types";

import { instructorResultsPageText } from "../constants/instructor-results-page-text";

const statusClasses: Record<ExamResultStatus, string> = {
  passed: "bg-emerald-100 text-emerald-800",
  failed: "bg-rose-100 text-rose-700",
  expected: "bg-amber-100 text-amber-800",
};

type ExamRegistryTableProps = {
  rows: ExamRegistryRow[];
};

export const ExamRegistryTable = ({ rows }: ExamRegistryTableProps) => {
  const text = instructorResultsPageText.exams;

  return (
    <Card>
      <CardHeader className="grid-cols-[1fr_auto] items-center">
        <div>
          <CardTitle className="flex flex-wrap items-center gap-2 text-sm font-semibold text-slate-900">
            {text.title}
            <Badge variant="secondary" className="bg-blue-50 text-blue-700">
              {text.badge}
            </Badge>
          </CardTitle>
          <p className="mt-1 text-xs text-slate-500">{text.note}</p>
        </div>
        <Button type="button" variant="outline" size="sm">
          {text.export}
        </Button>
      </CardHeader>

      <CardContent className="px-0 pb-0">
        <div className="overflow-x-auto">
          <table className="w-full min-w-300 border-collapse text-left">
            <thead>
              <tr className="bg-slate-50">
                <th className="px-4 py-2.5 text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
                  {text.columns.date}
                </th>
                <th className="px-4 py-2.5 text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
                  {text.columns.student}
                </th>
                <th className="px-4 py-2.5 text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
                  {text.columns.stage}
                </th>
                <th className="px-4 py-2.5 text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
                  {text.columns.result}
                </th>
                <th className="px-4 py-2.5 text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
                  {text.columns.penalty}
                </th>
                <th className="px-4 py-2.5 text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
                  {text.columns.attempt}
                </th>
                <th className="px-4 py-2.5 text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
                  {text.columns.comment}
                </th>
              </tr>
            </thead>
            <tbody>
              {rows.map((row) => (
                <tr key={row.id} className="border-t align-top text-sm">
                  <td className="whitespace-pre-line px-4 py-3 text-xs text-slate-600">
                    {row.date}
                  </td>
                  <td className="px-4 py-3">
                    <p className="font-semibold text-slate-900">{row.student}</p>
                    <p className="text-xs text-slate-500">{row.group}</p>
                  </td>
                  <td className="whitespace-pre-line px-4 py-3 text-slate-700">{row.stage}</td>
                  <td className="px-4 py-3">
                    <Badge variant="secondary" className={statusClasses[row.status]}>
                      {text.statuses[row.status]}
                    </Badge>
                  </td>
                  <td className="px-4 py-3 text-xs text-slate-600">{row.penalty}</td>
                  <td className="px-4 py-3 text-xs text-slate-600">{row.attempt}</td>
                  <td className="px-4 py-3 text-xs text-slate-500">{row.comment}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </CardContent>
    </Card>
  );
};
