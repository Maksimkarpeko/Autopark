import {
  CircleAlert,
  Clock,
  FileCheck,
  MapPin,
  MonitorPlay,
  Printer,
  ShieldCheck,
  UserCheck,
} from "lucide-react";

import { Badge, Button, Card, CardContent } from "@/shared/components";

import type { ExamDetailId, UpcomingExam } from "../types/exam-types";
import type { LucideIcon } from "lucide-react";

const detailIcons: Record<ExamDetailId, LucideIcon> = {
  schedule: Clock,
  place: MapPin,
  rules: ShieldCheck,
  chair: UserCheck,
};

type UpcomingExamCardProps = {
  exam: UpcomingExam;
};

export const UpcomingExamCard = ({ exam }: UpcomingExamCardProps) => {
  return (
    <Card className="border-l-4 border-l-emerald-700">
      <CardContent className="space-y-4 p-4">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div className="flex flex-wrap items-center gap-3">
            <Badge className="bg-emerald-700 uppercase text-white hover:bg-emerald-700">
              {exam.badge}
            </Badge>
            <span className="text-xs font-medium uppercase tracking-wide text-slate-500">
              {exam.stage}
            </span>
          </div>

          <Badge
            variant="outline"
            className="gap-1.5 border-slate-300 font-semibold uppercase text-slate-600"
          >
            <FileCheck />
            {exam.status}
          </Badge>
        </div>

        <div className="space-y-1">
          <h3 className="text-base font-semibold text-slate-900">{exam.title}</h3>
          <p className="text-xs text-slate-500">{exam.description}</p>
        </div>

        <div className="grid gap-3 sm:grid-cols-2 xl:grid-cols-4">
          {exam.details.map((detail) => {
            const Icon = detailIcons[detail.id];

            return (
              <div key={detail.id} className="space-y-1 rounded-lg bg-slate-50 p-3">
                <div className="flex items-center gap-1.5 text-[0.65rem] font-medium uppercase tracking-wide text-slate-500">
                  <Icon size={13} />
                  {detail.label}
                </div>
                <p className="text-sm font-semibold text-slate-900">{detail.value}</p>
                <p className="text-xs text-slate-500">{detail.note}</p>
              </div>
            );
          })}
        </div>

        <div className="flex flex-wrap items-center justify-between gap-3 border-t pt-3">
          <div className="flex items-center gap-2 text-xs text-slate-600">
            <CircleAlert size={14} className="shrink-0 text-slate-400" />
            {exam.requirement}
          </div>

          <div className="flex flex-wrap items-center gap-2">
            <Button variant="outline" size="sm">
              <Printer />
              {exam.printAction}
            </Button>
            <Button
              size="sm"
              className="bg-emerald-800 text-white hover:bg-emerald-900 active:translate-y-0"
            >
              <MonitorPlay />
              {exam.testAction}
            </Button>
          </div>
        </div>
      </CardContent>
    </Card>
  );
};
