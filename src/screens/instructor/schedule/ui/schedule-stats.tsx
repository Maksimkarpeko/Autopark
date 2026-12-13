import { CalendarDays, CheckCircle2, Gauge, ClipboardList } from "lucide-react";

import { Card, CardContent, Progress } from "@/shared/components";

import { instructorScheduleData } from "../constants/instructor-schedule-data";
import { instructorSchedulePageText } from "../constants/instructor-schedule-page-text";

export const ScheduleStats = () => {
  const { plan, conducted, planned, mileage } = instructorScheduleData.stats;
  const text = instructorSchedulePageText.stats;

  return (
    <div className="grid gap-3 md:grid-cols-4">
      <Card className="border-slate-200">
        <CardContent className="p-4">
          <div className="flex items-center justify-between">
            <span className="text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
              {text.plan}
            </span>
            <ClipboardList size={15} className="text-slate-400" />
          </div>
          <p className="mt-2 text-2xl font-bold text-slate-900">{plan.value}</p>
          <p className="text-xs text-slate-500">{plan.note}</p>
        </CardContent>
      </Card>

      <Card className="border-slate-200">
        <CardContent className="p-4">
          <div className="flex items-center justify-between">
            <span className="text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
              {text.conducted}
            </span>
            <CheckCircle2 size={15} className="text-emerald-600" />
          </div>
          <p className="mt-2 text-2xl font-bold text-slate-900">{conducted.value}</p>
          <p className="text-xs text-slate-500">{conducted.note}</p>
          <Progress value={conducted.percent} className="mt-2 h-1.5" />
        </CardContent>
      </Card>

      <Card className="border-slate-200">
        <CardContent className="p-4">
          <div className="flex items-center justify-between">
            <span className="text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
              {text.planned}
            </span>
            <CalendarDays size={15} className="text-blue-600" />
          </div>
          <p className="mt-2 text-2xl font-bold text-slate-900">{planned.value}</p>
          <p className="text-xs text-slate-500">{planned.note}</p>
        </CardContent>
      </Card>

      <Card className="border-slate-200">
        <CardContent className="p-4">
          <div className="flex items-center justify-between">
            <span className="text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
              {text.mileage}
            </span>
            <Gauge size={15} className="text-amber-600" />
          </div>
          <p className="mt-2 text-2xl font-bold text-slate-900">{mileage.value}</p>
          <p className="text-xs text-slate-500">{mileage.note}</p>
        </CardContent>
      </Card>
    </div>
  );
};
