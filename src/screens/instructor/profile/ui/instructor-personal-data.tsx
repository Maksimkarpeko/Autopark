import { Lock } from "lucide-react";

import { Card, CardContent } from "@/shared/components";

import type { InstructorProfileData } from "../types/instructor-profile-types";

import { instructorProfilePageText } from "../constants/instructor-profile-page-text";

type InstructorPersonalDataProps = {
  data: InstructorProfileData["personal"];
};

export const InstructorPersonalData = ({ data }: InstructorPersonalDataProps) => {
  const text = instructorProfilePageText.labels;

  const rows = [
    { label: text.tabularNumber, value: data.tabularNumber },
    { label: text.phone, value: data.phone },
    { label: text.email, value: data.email },
    { label: text.license, value: data.license },
    { label: text.certificate, value: data.certificate },
    { label: text.baseAutodrome, value: data.baseAutodrome },
  ];

  return (
    <Card className="border-slate-200">
      <CardContent className="px-4 py-2">
        {rows.map((row) => (
          <div
            key={row.label}
            className="flex flex-wrap items-center gap-x-6 gap-y-1 border-b border-slate-100 py-3 last:border-b-0"
          >
            <span className="w-64 shrink-0 text-xs text-slate-500">{row.label}</span>
            <span className="text-sm text-slate-900">{row.value}</span>
            <Lock size={12} className="ml-auto text-slate-400" />
          </div>
        ))}
      </CardContent>
    </Card>
  );
};
