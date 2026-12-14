import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
  InfoNote,
  InfoRow,
  StatusBadge,
} from "@/shared/components";

import type { MechanicProfileData } from "../types/mechanic-profile-types";

import { mechanicProfilePageText } from "../constants/mechanic-profile-page-text";

type MechanicQualificationCardProps = {
  data: MechanicProfileData["qualification"];
  note: string;
};

export const MechanicQualificationCard = ({ data, note }: MechanicQualificationCardProps) => {
  const text = mechanicProfilePageText.qualification;

  const rows = [
    { label: text.statusLabel, value: <StatusBadge tone="success">{data.status}</StatusBadge> },
    { label: text.documentLabel, value: data.document },
    { label: text.numberLabel, value: data.number },
    { label: text.validUntilLabel, value: data.validUntil },
  ];

  return (
    <Card className="border-slate-200">
      <CardHeader className="flex-row items-center border-b border-slate-100 pb-3">
        <CardTitle className="text-base font-bold">{text.title}</CardTitle>
      </CardHeader>
      <CardContent className="px-4 py-2">
        {rows.map((row) => (
          <InfoRow key={row.label} label={row.label} value={row.value} />
        ))}
        <p className="mt-3 text-xs text-slate-500">{data.note}</p>
        <InfoNote title={text.note} className="mt-3">
          {note}
        </InfoNote>
      </CardContent>
    </Card>
  );
};
