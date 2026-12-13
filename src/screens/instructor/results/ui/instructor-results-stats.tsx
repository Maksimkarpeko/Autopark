import { CheckCircle2, Clock3, UserCheck } from "lucide-react";

import { Card, CardContent } from "@/shared/components";

import { instructorResultsData } from "../constants/instructor-results-data";
import { instructorResultsPageText } from "../constants/instructor-results-page-text";

export const InstructorResultsStats = () => {
  const { hours, mastery, exam } = instructorResultsData.stats;
  const text = instructorResultsPageText.stats;

  return (
    <div className="grid gap-3 md:grid-cols-3">
      <Card className="border-slate-200">
        <CardContent className="flex items-start justify-between p-4">
          <div>
            <p className="text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
              {text.hours}
            </p>
            <p className="mt-2 text-2xl font-bold text-slate-900">
              {hours.value}{" "}
              <span className="text-xs font-semibold text-emerald-700">{hours.change}</span>
            </p>
            <p className="text-xs text-slate-500">{hours.note}</p>
          </div>
          <Clock3 size={18} className="text-emerald-700" />
        </CardContent>
      </Card>

      <Card className="border-slate-200">
        <CardContent className="flex items-start justify-between p-4">
          <div>
            <p className="text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
              {text.mastery}
            </p>
            <p className="mt-2 text-2xl font-bold text-slate-900">
              {mastery.value}{" "}
              <span className="text-xs font-semibold text-emerald-700">{mastery.change}</span>
            </p>
            <p className="text-xs text-slate-500">{mastery.note}</p>
          </div>
          <CheckCircle2 size={18} className="text-emerald-700" />
        </CardContent>
      </Card>

      <Card className="border-slate-200">
        <CardContent className="flex items-start justify-between p-4">
          <div>
            <p className="text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
              {text.exam}
            </p>
            <p className="mt-2 text-2xl font-bold text-slate-900">{exam.value}</p>
            <p className="text-xs text-slate-500">{exam.note}</p>
            <p className="text-xs text-amber-700">{exam.detail}</p>
          </div>
          <UserCheck size={18} className="text-amber-700" />
        </CardContent>
      </Card>
    </div>
  );
};
