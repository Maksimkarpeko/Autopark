import { Building, Flag, MapPin } from "lucide-react";

import { Badge } from "@/shared/components";

import type { ExamLocationId, ExamSession } from "../types/exam-types";
import type { LucideIcon } from "lucide-react";

import { ExamAccessPill } from "./exam-access-pill";

const locationIcons: Record<ExamLocationId, LucideIcon> = {
  classroom: MapPin,
  autodrome: Flag,
  trafficInspection: Building,
};

type ExamSessionRowProps = {
  session: ExamSession;
};

export const ExamSessionRow = ({ session }: ExamSessionRowProps) => {
  const LocationIcon = locationIcons[session.locationId];

  return (
    <tr className="border-t align-top">
      <td className="px-4 py-3 whitespace-nowrap">
        <p className="text-xs font-semibold text-slate-900">{session.date}</p>
        <p className="text-xs text-slate-500">{session.time}</p>
      </td>

      <td className="px-4 py-3">
        <div className="flex flex-wrap items-center gap-2">
          <p className="text-sm font-medium text-slate-900">{session.title}</p>
          {session.tag ? (
            <Badge variant="secondary" className="uppercase text-slate-600">
              {session.tag}
            </Badge>
          ) : null}
        </div>
        <p className="mt-1 text-xs text-slate-500">{session.description}</p>
      </td>

      <td className="px-4 py-3">
        <div className="flex items-center gap-1.5 text-sm text-slate-800">
          <LocationIcon size={14} className="shrink-0 text-slate-500" />
          {session.location}
        </div>
        <p className="mt-1 pl-5 text-xs text-slate-500">{session.locationDetail}</p>
      </td>

      <td className="px-4 py-3">
        <ExamAccessPill status={session.status} />
      </td>
    </tr>
  );
};
