import { Car, CheckCircle2 } from "lucide-react";

import { Badge, Card, CardContent } from "@/shared/components";

import type { InstructorProfileData } from "../types/instructor-profile-types";

import { instructorProfilePageText } from "../constants/instructor-profile-page-text";

type InstructorVehicleCardProps = {
  data: InstructorProfileData["vehicle"];
};

export const InstructorVehicleCard = ({ data }: InstructorVehicleCardProps) => {
  const text = instructorProfilePageText.labels;

  return (
    <Card className="border-slate-200">
      <CardContent className="space-y-4 p-4">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <h3 className="text-sm font-semibold text-slate-900">{text.vehicleTitle}</h3>
          <Badge variant="secondary" className="bg-emerald-100 text-emerald-800">
            {data.status}
          </Badge>
        </div>

        <div className="flex items-center gap-3 rounded-lg bg-slate-50 p-3">
          <div className="flex size-12 shrink-0 items-center justify-center rounded-lg bg-blue-100 text-blue-700">
            <Car size={22} />
          </div>
          <div>
            <p className="font-semibold text-slate-900">{data.model}</p>
            <p className="font-mono text-xs text-slate-600">{data.plate}</p>
            <p className="text-xs text-slate-500">
              {data.type} · {data.transmission}
            </p>
          </div>
        </div>

        <div className="space-y-3 text-xs">
          <div className="flex flex-wrap gap-x-6 gap-y-1">
            <span className="w-56 shrink-0 text-slate-500">{text.sts}</span>
            <span className="text-slate-900">{data.sts}</span>
          </div>
          <div className="flex flex-wrap gap-x-6 gap-y-1">
            <span className="w-56 shrink-0 text-slate-500">{text.equipment}</span>
            <span className="text-slate-900">{data.equipment}</span>
          </div>
          <div className="flex flex-wrap gap-x-6 gap-y-1">
            <span className="w-56 shrink-0 text-slate-500">{text.gaiMark}</span>
            <span className="flex items-center gap-1 text-emerald-700">
              <CheckCircle2 size={13} />
              {data.gaiMark}
            </span>
          </div>
          <div className="flex flex-wrap gap-x-6 gap-y-1">
            <span className="w-56 shrink-0 text-slate-500">{text.maintenance}</span>
            <span className="text-slate-900">{data.maintenance}</span>
          </div>
        </div>
      </CardContent>
    </Card>
  );
};
