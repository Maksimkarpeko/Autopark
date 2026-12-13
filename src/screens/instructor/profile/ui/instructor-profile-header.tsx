import { Award } from "lucide-react";

import { Badge, Card, CardContent } from "@/shared/components";

import type { InstructorProfileData } from "../types/instructor-profile-types";

import { instructorProfilePageText } from "../constants/instructor-profile-page-text";

type InstructorProfileHeaderProps = {
  data: InstructorProfileData;
};

export const InstructorProfileHeader = ({ data }: InstructorProfileHeaderProps) => {
  const text = instructorProfilePageText;

  return (
    <Card className="border-slate-200">
      <CardContent className="flex flex-wrap items-center gap-4 p-5">
        <div className="relative">
          <div className="flex size-20 items-center justify-center rounded-xl bg-emerald-900 text-2xl font-bold text-white">
            {data.initials}
          </div>
          <Award
            size={18}
            className="absolute -bottom-1 -right-1 rounded-full bg-white text-emerald-700"
          />
        </div>

        <div className="flex-1 space-y-1">
          <p className="text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
            {data.categoryLabel}
          </p>
          <h2 className="text-lg font-bold text-slate-900">{data.name}</h2>
          <p className="text-sm text-slate-500">{data.position}</p>
          <Badge variant="secondary" className="bg-emerald-100 text-emerald-800">
            {data.status}
          </Badge>
        </div>

        <div className="flex gap-6">
          <div>
            <p className="text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
              {text.labels.experience}
            </p>
            <p className="text-xl font-bold text-slate-900">{data.experience}</p>
            <p className="text-xs text-slate-500">{data.experienceSince}</p>
          </div>

          <div>
            <p className="text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
              {text.labels.drivingExperience}
            </p>
            <p className="text-xl font-bold text-slate-900">{data.drivingExperience}</p>
            <p className="text-xs text-slate-500">{data.drivingNote}</p>
          </div>
        </div>
      </CardContent>
    </Card>
  );
};
