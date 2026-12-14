import { Card, CardContent, CardHeader, CardTitle, InfoRow } from "@/shared/components";

import type { MechanicProfileData } from "../types/mechanic-profile-types";

import { mechanicProfilePageText } from "../constants/mechanic-profile-page-text";

type MechanicPersonalCardProps = {
  data: MechanicProfileData;
};

export const MechanicPersonalCard = ({ data }: MechanicPersonalCardProps) => {
  const text = mechanicProfilePageText.personal;

  const rows = [
    { label: text.fio, value: data.name },
    { label: text.position, value: data.position },
    { label: text.department, value: data.department },
    { label: text.phone, value: data.phone },
    { label: text.email, value: data.email },
  ];

  return (
    <Card className="border-slate-200">
      <CardHeader className="flex-row items-center justify-between border-b border-slate-100 pb-3">
        <CardTitle className="text-base font-bold">{text.title}</CardTitle>
      </CardHeader>
      <CardContent className="px-4 py-2">
        {rows.map((row) => (
          <InfoRow key={row.label} label={row.label} value={row.value} />
        ))}
      </CardContent>
    </Card>
  );
};
