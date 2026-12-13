import { CalendarDays, ClipboardList, Monitor, ShieldCheck } from "lucide-react";

import { Badge, Card, CardContent } from "@/shared/components";

import { teacherExamsData } from "../constants/teacher-exams-data";

export const ExamSessionCard = () => {
  const { session } = teacherExamsData;

  return (
    <Card className="border-slate-200">
      <CardContent className="space-y-4 p-4">
        <div className="flex flex-wrap items-center gap-2">
          <Badge variant="secondary" className="bg-emerald-100 text-emerald-800">
            <ShieldCheck size={12} />
            {session.ongoing}
          </Badge>

          <Badge variant="secondary" className="bg-slate-100 text-slate-700">
            {session.group}
          </Badge>

          <span className="text-xs text-slate-500">{session.idLabel}</span>
        </div>

        <div>
          <h2 className="text-base font-semibold text-slate-900">{session.examTitle}</h2>
        </div>

        <div className="flex flex-wrap items-center gap-x-6 gap-y-2 text-xs text-slate-600">
          <span className="flex items-center gap-1.5">
            <CalendarDays size={14} className="text-slate-400" />
            {session.date}
          </span>
          <span className="flex items-center gap-1.5">
            <Monitor size={14} className="text-slate-400" />
            {session.location}
          </span>
          <span className="flex items-center gap-1.5">
            <ClipboardList size={14} className="text-slate-400" />
            {session.chairman}
          </span>
        </div>

        <div className="flex items-start gap-3 rounded-lg bg-slate-50 p-3">
          <div className="flex size-9 shrink-0 items-center justify-center rounded-lg bg-blue-100 text-blue-700">
            <ClipboardList size={17} />
          </div>

          <div>
            <p className="text-sm font-semibold text-slate-900">{session.regulationsTitle}</p>
            {session.regulations.map((item) => (
              <p key={item} className="text-xs leading-5 text-slate-500">
                {item}
              </p>
            ))}
          </div>
        </div>
      </CardContent>
    </Card>
  );
};
