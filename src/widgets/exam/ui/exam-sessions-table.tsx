import { CalendarCheck } from "lucide-react";

import { ExamSessionRow } from "@/entities/exam";
import { Card, CardContent, CardHeader, CardTitle } from "@/shared/components";

import type { ExamSession } from "@/entities/exam";

type ExamSessionsTableProps = {
  sessions: ExamSession[];
  title: string;
  asideLabel: string;
  columnLabels: { dateTime: string; title: string; location: string; status: string };
};

export const ExamSessionsTable = ({
  asideLabel,
  columnLabels,
  sessions,
  title,
}: ExamSessionsTableProps) => {
  return (
    <Card>
      <CardHeader className="grid-cols-[1fr_auto] items-center">
        <CardTitle className="flex items-center gap-2 text-sm font-semibold text-slate-900">
          <CalendarCheck size={16} className="text-emerald-700" />
          {title}
        </CardTitle>
        <span className="text-right text-[0.65rem] font-medium uppercase tracking-wide text-slate-500">
          {asideLabel}
        </span>
      </CardHeader>

      <CardContent className="px-0 pb-0">
        <div className="overflow-x-auto">
          <table className="w-full min-w-175 border-collapse text-left">
            <thead>
              <tr className="bg-slate-50">
                <th className="px-4 py-2.5 text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
                  {columnLabels.dateTime}
                </th>
                <th className="px-4 py-2.5 text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
                  {columnLabels.title}
                </th>
                <th className="px-4 py-2.5 text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
                  {columnLabels.location}
                </th>
                <th className="px-4 py-2.5 text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
                  {columnLabels.status}
                </th>
              </tr>
            </thead>
            <tbody>
              {sessions.map((session) => (
                <ExamSessionRow key={session.id} session={session} />
              ))}
            </tbody>
          </table>
        </div>
      </CardContent>
    </Card>
  );
};
