import { Car, ClipboardList } from "lucide-react";

import { Badge, Button, Card, CardContent, CardHeader, CardTitle } from "@/shared/components";

import type { DrivingResult, DrivingResultStatus } from "../types/instructor-results-types";

import { instructorResultsPageText } from "../constants/instructor-results-page-text";

const statusClasses: Record<DrivingResultStatus, string> = {
  passed: "bg-emerald-100 text-emerald-800",
  completed: "bg-emerald-50 text-emerald-700",
  needsWork: "bg-amber-100 text-amber-800",
  pending: "bg-blue-50 text-blue-700",
};

type DrivingResultsTableProps = {
  results: DrivingResult[];
};

export const DrivingResultsTable = ({ results }: DrivingResultsTableProps) => {
  const text = instructorResultsPageText.driving;

  return (
    <Card>
      <CardHeader className="grid-cols-[1fr_auto] items-center">
        <CardTitle className="flex flex-wrap items-center gap-2 text-sm font-semibold text-slate-900">
          <ClipboardList size={16} className="text-emerald-700" />
          {text.title}
          <Badge variant="secondary" className="bg-slate-100 text-slate-600">
            {results.length} {text.countLabel}
          </Badge>
        </CardTitle>
        <Button type="button" variant="outline" size="sm" className="gap-2">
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
                  {text.columns.topic}
                </th>
                <th className="px-4 py-2.5 text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
                  {text.columns.result}
                </th>
                <th className="px-4 py-2.5 text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
                  {text.columns.time}
                </th>
                <th className="px-4 py-2.5 text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
                  {text.columns.comment}
                </th>
                <th className="px-4 py-2.5 text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
                  {text.columns.actions}
                </th>
              </tr>
            </thead>
            <tbody>
              {results.map((result) => (
                <tr key={result.id} className="border-t align-top text-sm">
                  <td className="whitespace-pre-line px-4 py-3 text-xs text-slate-600">
                    {result.date}
                  </td>
                  <td className="px-4 py-3">
                    <p className="font-semibold text-slate-900">{result.student}</p>
                    <p className="text-xs text-slate-500">
                      {result.group} • Договор № {result.contract}
                    </p>
                  </td>
                  <td className="px-4 py-3">
                    <p className="text-slate-900">{result.topic}</p>
                    <p className="mt-1 flex items-center gap-1 text-xs text-slate-500">
                      <Car size={12} />
                      {result.location}
                    </p>
                  </td>
                  <td className="px-4 py-3">
                    <Badge variant="secondary" className={statusClasses[result.status]}>
                      {text.statuses[result.status]}
                    </Badge>
                  </td>
                  <td className="px-4 py-3 text-xs text-slate-600">{result.time}</td>
                  <td className="px-4 py-3 text-xs text-slate-500">{result.comment}</td>
                  <td className="px-4 py-3">
                    <Button type="button" size="xs" variant="outline">
                      {result.status === "pending" ? text.add : text.change}
                    </Button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </CardContent>
    </Card>
  );
};
