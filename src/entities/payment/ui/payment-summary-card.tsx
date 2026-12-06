import { Card, CardContent } from "@/shared/components";

import type { LucideIcon } from "lucide-react";
import type { ReactNode } from "react";

type PaymentSummaryCardProps = {
  label: string;
  note: string;
  value: string;
  icon: LucideIcon;
  footer?: ReactNode;
};

export const PaymentSummaryCard = ({
  footer,
  icon,
  label,
  note,
  value,
}: PaymentSummaryCardProps) => {
  const Icon = icon;

  return (
    <Card className="border-slate-200">
      <CardContent className="flex h-full flex-col gap-3 p-4">
        <div className="flex items-center justify-between gap-3">
          <span className="text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
            {label}
          </span>
          <Icon size={15} className="shrink-0 text-slate-400" />
        </div>

        <div>
          <p className="text-xs text-slate-500">{note}</p>
          <p className="mt-0.5 text-2xl font-bold tracking-tight text-slate-900">{value}</p>
        </div>

        {footer ? <div className="mt-auto">{footer}</div> : null}
      </CardContent>
    </Card>
  );
};
