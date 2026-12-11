import { CalendarClock, CircleCheck, FileText } from "lucide-react";

import { PaymentSummaryCard } from "@/entities/payment";
import { Progress } from "@/shared/components";

import type { PaymentSummary } from "@/entities/payment";

import { paymentPageText } from "../constants/payment-page-text";

type PaymentSummaryCardsProps = {
  summary: PaymentSummary;
};

export const PaymentSummaryCards = ({ summary }: PaymentSummaryCardsProps) => {
  return (
    <div className="grid gap-3 md:grid-cols-3">
      <PaymentSummaryCard
        icon={FileText}
        label={`${paymentPageText.contractLabel} ${summary.contractNumber}`}
        note={paymentPageText.contractNote}
        value={summary.totalPrice}
        footer={
          <div className="flex flex-wrap items-center justify-between gap-2 border-t border-slate-100 pt-2 text-xs text-slate-500">
            <span>{summary.category}</span>
            <span>{summary.hours}</span>
          </div>
        }
      />

      <PaymentSummaryCard
        icon={CircleCheck}
        label={paymentPageText.paidLabel}
        note={paymentPageText.paidNote}
        value={summary.paidAmount}
        footer={
          <div className="space-y-1.5">
            <div className="flex items-center justify-between text-[0.65rem] font-medium text-slate-500">
              <span>
                {`${paymentPageText.stagesPaid} ${summary.paidStages} ${paymentPageText.stagesOf} ${summary.totalStages}`}
              </span>
              <span>{summary.progress}%</span>
            </div>
            <Progress value={summary.progress} className="h-1.5" />
          </div>
        }
      />

      <PaymentSummaryCard
        icon={CalendarClock}
        label={paymentPageText.debtLabel}
        note={paymentPageText.debtNote}
        value={summary.debtAmount}
        footer={
          <div className="flex flex-wrap items-center gap-1.5 text-xs text-slate-500">
            <CalendarClock size={13} className="shrink-0" />
            {paymentPageText.thirdPaymentDue}
            <span className="font-medium text-slate-900">{summary.nextPaymentDue}</span>
          </div>
        }
      />
    </div>
  );
};
