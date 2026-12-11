import { cn } from "cn";

import { Badge } from "@/shared/components";

import type { TeacherLessonCardProps } from "../types/teacher-lesson-card-types";

import { teacherScheduleText } from "../constants/teacher-schedule-text";

const statusLabels: Record<TeacherLessonCardProps["status"], string> = {
  conducted: teacherScheduleText.status.conducted,
  planned: teacherScheduleText.status.planned,
  today: teacherScheduleText.status.today,
};

const statusBadgeClasses: Record<TeacherLessonCardProps["status"], string> = {
  conducted: "bg-emerald-100 text-emerald-800",
  planned: "bg-amber-100 text-amber-800",
  today: "bg-emerald-700 text-white",
};

const statusBorderClasses: Record<TeacherLessonCardProps["status"], string> = {
  conducted: "",
  planned: "",
  today: "ring-1 ring-emerald-700",
};

export const TeacherLessonCard = ({
  date,
  weekday,
  group,
  time,
  duration,
  theme,
  auditorium,
  attendance,
  status,
  isFocused = false,
  onClick,
}: TeacherLessonCardProps) => {
  return (
    <article
      onClick={onClick}
      className={cn(
        "group relative flex flex-col gap-3 rounded-lg border p-3 transition-colors hover:bg-slate-50 cursor-pointer",
        statusBorderClasses[status],
        isFocused && "ring-2 ring-emerald-700 bg-emerald-50",
      )}
    >
      <div className="flex items-start gap-3">
        <div className="flex size-12 shrink-0 flex-col items-center justify-center rounded-lg bg-emerald-700 text-white">
          <span className="text-[0.65rem] font-bold uppercase tracking-wider">{date}</span>
          <span className="text-[0.6rem] font-semibold uppercase tracking-wider">{weekday}</span>
        </div>

        <div className="flex-1 space-y-1.5">
          <div className="flex items-center gap-2">
            <span className="text-xs font-medium text-slate-600">{group}</span>
            {isFocused && (
              <Badge
                variant="secondary"
                className="text-[0.55rem] bg-emerald-50 text-emerald-700 border-emerald-200"
              >
                {teacherScheduleText.status.inFocus}
              </Badge>
            )}
          </div>
          <div className="flex items-center gap-1 text-xs text-slate-500">
            <span>{time}</span>
            <span className="text-slate-400">•</span>
            <span>{duration}</span>
          </div>

          <h3 className="text-sm font-semibold text-slate-900 leading-tight">{theme}</h3>

          <div className="flex items-center gap-2 text-xs text-slate-500">
            <span className="font-medium">{auditorium}</span>
            <span className="font-semibold">{attendance}</span>
          </div>
        </div>

        <Badge variant="secondary" className={statusBadgeClasses[status]}>
          {statusLabels[status]}
        </Badge>
      </div>
    </article>
  );
};
