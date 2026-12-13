import { Bell, Clock3 } from "lucide-react";

import { Badge, Button, Card, CardContent, CardHeader, CardTitle } from "@/shared/components";

import type { Retake } from "../types/teacher-results-types";

import { teacherResultsPageText } from "../constants/teacher-results-page-text";

type RetakesTableProps = {
  retakes: Retake[];
};

export const RetakesTable = ({ retakes }: RetakesTableProps) => {
  const text = teacherResultsPageText.retakes;

  return (
    <Card>
      <CardHeader className="grid-cols-[1fr_auto] items-center">
        <div className="flex items-start gap-3">
          <div className="flex size-9 shrink-0 items-center justify-center rounded-lg bg-rose-50 text-rose-600">
            <Clock3 size={18} />
          </div>

          <div>
            <CardTitle className="flex items-center gap-2 text-sm font-semibold text-slate-900">
              {text.title}
            </CardTitle>
            <p className="mt-1 text-xs text-slate-500">{text.subtitle}</p>
          </div>
        </div>

        <Button type="button" size="sm" variant="outline" className="gap-1.5">
          <Bell size={13} />
          {text.notify}
        </Button>
      </CardHeader>

      <CardContent className="px-0 pb-0">
        <div className="overflow-x-auto">
          <table className="w-full min-w-275 border-collapse text-left">
            <thead>
              <tr className="bg-slate-50">
                <th className="px-4 py-2.5 text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
                  {text.columns.student}
                </th>
                <th className="px-4 py-2.5 text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
                  {text.columns.group}
                </th>
                <th className="px-4 py-2.5 text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
                  {text.columns.topic}
                </th>
                <th className="px-4 py-2.5 text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
                  {text.columns.firstAttempt}
                </th>
                <th className="px-4 py-2.5 text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
                  {text.columns.retakeDate}
                </th>
                <th className="px-4 py-2.5 text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
                  {text.columns.status}
                </th>
                <th className="px-4 py-2.5 text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
                  {text.columns.action}
                </th>
              </tr>
            </thead>
            <tbody>
              {retakes.map((retake) => (
                <tr key={retake.id} className="border-t align-top text-sm">
                  <td className="px-4 py-3">
                    <p className="font-semibold text-slate-900">{retake.student}</p>
                    <p className="mt-1 text-xs text-slate-500">{retake.contract}</p>
                  </td>
                  <td className="px-4 py-3">
                    <Badge variant="secondary" className="bg-slate-100 text-slate-700">
                      {retake.group}
                    </Badge>
                  </td>
                  <td className="px-4 py-3 text-slate-700">{retake.topic}</td>
                  <td className="px-4 py-3 text-xs font-semibold text-rose-700">
                    {retake.firstAttempt}
                  </td>
                  <td className="px-4 py-3 text-xs text-slate-700">{retake.retakeDate}</td>
                  <td className="px-4 py-3">
                    <span className="flex items-center gap-1.5 text-xs font-medium text-rose-700">
                      <span className="size-1.5 rounded-full bg-rose-600" />
                      {retake.status}
                    </span>
                  </td>
                  <td className="px-4 py-3">
                    <Button type="button" size="xs" variant="outline">
                      {text.action}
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
