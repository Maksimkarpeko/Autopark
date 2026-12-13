import { BarChart3, BookOpen, Clock3 } from "lucide-react";

import { Card, CardContent, Progress } from "@/shared/components";

import { teacherResultsData } from "../constants/teacher-results-data";
import { teacherResultsPageText } from "../constants/teacher-results-page-text";

export const SummaryCards = () => {
  const { performance, cuts, retakes } = teacherResultsData.stats;
  const text = teacherResultsPageText.stats;

  return (
    <div className="grid gap-3 md:grid-cols-3">
      <Card className="border-slate-200">
        <CardContent className="space-y-2 p-4">
          <div className="flex items-center justify-between">
            <span className="text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
              {text.qualityLabel}
            </span>
            <BarChart3 size={15} className="text-slate-400" />
          </div>

          <p className="text-sm font-semibold text-slate-900">{text.performanceTitle}</p>

          <div className="flex items-end gap-2">
            <span className="text-3xl font-bold tracking-tight text-slate-900">
              {performance.value}
            </span>
            <span className="mb-1 text-xs font-semibold text-emerald-700">
              ↗ {performance.change}
            </span>
          </div>

          <p className="flex items-center gap-1.5 text-xs text-slate-500">
            <span className="size-1.5 rounded-full bg-emerald-600" />
            {performance.note}
          </p>

          <Progress value={performance.progress} className="h-1.5" />
        </CardContent>
      </Card>

      <Card className="border-slate-200">
        <CardContent className="space-y-2 p-4">
          <div className="flex items-center justify-between">
            <span className="text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
              {text.cutsLabel}
            </span>
            <BookOpen size={15} className="text-slate-400" />
          </div>

          <p className="text-sm font-semibold text-slate-900">{text.cutsTitle}</p>

          <div className="flex items-end gap-2">
            <span className="text-3xl font-bold tracking-tight text-slate-900">{cuts.value}</span>
            <span className="mb-1 text-xs text-slate-500">{cuts.unit}</span>
          </div>

          <p className="flex items-center gap-1.5 text-xs text-slate-500">
            <span className="size-1.5 rounded-full bg-blue-600" />
            {cuts.note}
          </p>

          <Progress value={cuts.progress} className="h-1.5 bg-blue-100" />
        </CardContent>
      </Card>

      <Card className="border-slate-200">
        <CardContent className="space-y-2 p-4">
          <div className="flex items-center justify-between">
            <span className="text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
              {text.retakesLabel}
            </span>
            <Clock3 size={15} className="text-rose-500" />
          </div>

          <p className="text-sm font-semibold text-slate-900">{text.retakesTitle}</p>

          <div className="flex items-end gap-2">
            <span className="text-3xl font-bold tracking-tight text-rose-700">{retakes.value}</span>
            <span className="mb-1 text-xs text-slate-500">{retakes.unit}</span>
          </div>

          <p className="flex items-center gap-1.5 text-xs text-rose-700">
            <span className="size-1.5 rounded-full bg-rose-600" />
            {retakes.note}
          </p>

          <div className="mt-2 h-1.5 rounded-full bg-slate-100">
            <div className="h-full w-1/4 rounded-full bg-rose-500" />
          </div>
        </CardContent>
      </Card>
    </div>
  );
};
