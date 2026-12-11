import { CheckCircle2, ShieldCheck } from "lucide-react";

import { Badge, Card, CardContent, CardHeader, CardTitle } from "@/shared/components";

import type { QualificationData } from "../constants/teacher-profile-data";

type QualificationCardProps = {
  data: QualificationData;
  text: {
    title: string;
    statusLabel: string;
    documentLabel: string;
    validUntilLabel: string;
    signatureLabel: string;
    note: string;
  };
};

export const QualificationCard = ({ data, text }: QualificationCardProps) => {
  const rows = [
    {
      label: text.statusLabel,
      value: (
        <Badge variant="secondary" className="bg-emerald-100 text-emerald-800">
          {data.status}
        </Badge>
      ),
    },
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
          <div
            key={row.label}
            className="flex flex-wrap items-center gap-x-6 gap-y-1 border-b border-slate-100 py-3 last:border-b-0"
          >
            <span className="w-60 shrink-0 text-xs text-slate-500">{row.label}</span>
            <span className="text-sm text-slate-900">{row.value}</span>
          </div>
        ))}

        <div className="mt-2 flex items-start gap-2 rounded-lg border border-slate-200 bg-[#f4f4fc] px-4 py-3 text-xs leading-5 text-slate-600">
          <CheckCircle2 className="mt-0.5 size-4 shrink-0 text-emerald-700" />
          <span>{text.note}</span>
        </div>
      </CardContent>
    </Card>
  );
};
