import { Car, CheckCircle2 } from "lucide-react";

import { Card, CardContent, InfoRow, StatusBadge } from "@/shared/components";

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
          <StatusBadge tone="success">{data.status}</StatusBadge>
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

        <div className="space-y-0">
          <InfoRow label={text.sts} value={data.sts} />
          <InfoRow label={text.equipment} value={data.equipment} />
          <InfoRow
            label={text.gaiMark}
            value={
              <span className="flex items-center gap-1 text-emerald-700">
                <CheckCircle2 size={13} />
                {data.gaiMark}
              </span>
            }
          />
          <InfoRow label={text.maintenance} value={data.maintenance} />
        </div>
      </CardContent>
    </Card>
  );
};
