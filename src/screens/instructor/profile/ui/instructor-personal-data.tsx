import { Lock } from "lucide-react";

import { Card, CardContent, InfoRow } from "@/shared/components";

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
          <InfoRow
            key={row.label}
            label={row.label}
            value={row.value}
            trailing={<Lock size={12} />}
          />
        ))}
      </CardContent>
    </Card>
  );
};
