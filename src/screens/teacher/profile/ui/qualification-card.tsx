import { CheckCircle2, ShieldCheck } from "lucide-react";

import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
  InfoNote,
  InfoRow,
  StatusBadge,
} from "@/shared/components";

import type {
  QualificationData,
  TeacherQualificationTypeText,
} from "../types/teacher-profile-types";

type QualificationCardProps = {
  data: QualificationData;
  text: TeacherQualificationTypeText;
};

export const QualificationCard = ({ data, text }: QualificationCardProps) => {
  const rows = [
    { label: text.statusLabel, value: <StatusBadge tone="success">{data.status}</StatusBadge> },
    { label: text.documentLabel, value: data.document },
    { label: text.validUntilLabel, value: data.validUntil },
    { label: text.signatureLabel, value: data.signature },
  ];

  return (
    <Card className="border-slate-200">
      <CardHeader className="flex flex-row items-center gap-2 border-b border-slate-100 pb-3">
        <ShieldCheck className="size-5 text-slate-600" />
        <CardTitle className="text-base font-bold">{text.title}</CardTitle>
      </CardHeader>

      <CardContent className="space-y-0 px-4 py-2">
        {rows.map((row) => (
          <InfoRow
            key={row.label}
            label={row.label}
            value={row.value}
            className="[&>span:first-child]:w-60"
          />
        ))}

        <InfoNote icon={CheckCircle2} tone="success" className="mt-2">
          {text.note}
        </InfoNote>
      </CardContent>
    </Card>
  );
};
