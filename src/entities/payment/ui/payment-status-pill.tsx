import { cn } from "cn";

import { Badge } from "@/shared/components";

import type { PaymentStatus } from "../types/payment-types";

import { paymentStatusMeta, paymentToneClasses } from "../constants/payment-labels";

type PaymentStatusPillProps = {
  status: PaymentStatus;
};

export const PaymentStatusPill = ({ status }: PaymentStatusPillProps) => {
  const meta = paymentStatusMeta[status];

  return (
    <Badge
      variant="secondary"
      className={cn(
        "h-auto gap-1.5 px-2 py-1 font-semibold uppercase",
        paymentToneClasses[meta.tone],
      )}
    >
      <span className="size-1.5 rounded-full bg-current" />
      {meta.label}
    </Badge>
  );
};
