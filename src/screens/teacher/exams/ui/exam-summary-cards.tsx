import { AlertTriangle, Clock3, TrendingUp } from "lucide-react";

import { Card, CardContent } from "@/shared/components";

import { teacherExamsData } from "../constants/teacher-exams-data";
import { teacherExamsPageText } from "../constants/teacher-exams-page-text";

export const ExamSummaryCards = () => {
  const { performance, averageTime, difficultTopic } = teacherExamsData.summary;

  return (
    <div className="grid gap-3 md:grid-cols-3">
      <Card className="border-slate-200">
        <CardContent className="flex items-center gap-4 p-4">
          <div
            className="flex size-18 shrink-0 items-center justify-center rounded-full"
            style={{
              background: `conic-gradient(var(--primary-700) ${performance.percent}%, #e2e8f0 0)`,
            }}
          >
            <div className="flex size-14 items-center justify-center rounded-full bg-white text-sm font-bold text-slate-900">
              {performance.percent}%
            </div>
          </div>

          <div className="space-y-1">
            <div className="flex items-center gap-1 text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
              <TrendingUp size={13} />
              {teacherExamsPageText.summary.performanceLabel}
            </div>
            <p className="text-sm font-semibold text-slate-900">{performance.value}</p>
            <p className="text-xs text-slate-500">{performance.note}</p>
          </div>
        </CardContent>
      </Card>

      <Card className="border-slate-200">
        <CardContent className="flex items-center gap-4 p-4">
          <div className="flex size-12 shrink-0 items-center justify-center rounded-lg bg-blue-50 text-blue-700">
            <Clock3 size={22} />
          </div>

          <div className="space-y-1">
            <p className="text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
              {teacherExamsPageText.summary.averageTimeLabel}
            </p>
            <p className="text-sm font-semibold text-slate-900">{averageTime.value}</p>
            <p className="text-xs text-slate-500">{averageTime.note}</p>
          </div>
        </CardContent>
      </Card>

      <Card className="border-slate-200">
        <CardContent className="flex items-center gap-4 p-4">
          <div className="flex size-12 shrink-0 items-center justify-center rounded-lg bg-amber-50 text-amber-700">
            <AlertTriangle size={22} />
          </div>

          <div className="space-y-1">
            <p className="text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
              {teacherExamsPageText.summary.difficultTopicLabel}
            </p>
            <p className="text-sm font-semibold text-slate-900">{difficultTopic.value}</p>
            <p className="text-xs text-slate-500">{difficultTopic.note}</p>
          </div>
        </CardContent>
      </Card>
    </div>
  );
};
