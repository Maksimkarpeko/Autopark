import { cn } from "cn";
import { ArrowRight, ChevronDown, FileText } from "lucide-react";

import { paymentDetails, paymentSummary } from "@/entities/payment";
import { Button, Card, CardContent } from "@/shared/components";

import { paymentPageText } from "../constants/payment-page-text";

type PaymentDetailsProps = {
  isDetailsOpen: boolean;
  onToggle: () => void;
};

export const PaymentDetails = ({ isDetailsOpen, onToggle }: PaymentDetailsProps) => {
  return (
    <Card className="border-slate-200">
      <CardContent className="space-y-4 p-4">
        <button
          type="button"
          aria-expanded={isDetailsOpen}
          onClick={onToggle}
          className="flex w-full items-center justify-between gap-3 text-left "
        >
          <div className="flex items-center gap-2">
            <div className="flex size-8 shrink-0 items-center justify-center rounded-full bg-emerald-50 text-emerald-700">
              <FileText size={15} />
            </div>

            <div>
              <p className="text-sm font-semibold text-slate-900">{paymentPageText.detailsTitle}</p>
              <p className="text-xs text-slate-500">
                {`${paymentPageText.detailsSubtitle} ${paymentPageText.contractNumberPrefix} ${paymentSummary.contractNumber} ${paymentPageText.contractDatePrefix} ${paymentSummary.contractDate} ${paymentPageText.contractDateSuffix}`}
              </p>
            </div>
          </div>

          <span className="flex shrink-0 items-center gap-1 text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
            {isDetailsOpen ? paymentPageText.detailsHide : paymentPageText.detailsShow}
            <ChevronDown
              size={14}
              className={cn("transition-transform", isDetailsOpen && "rotate-180")}
            />
          </span>
        </button>

        {isDetailsOpen ? (
          <div className="grid gap-3 md:grid-cols-3">
            {paymentDetails.map((detail) => (
              <div key={detail.id} className="space-y-1.5 rounded-lg bg-slate-50 p-3">
                <p className="text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
                  {detail.label}
                </p>
                <p className="text-sm font-semibold text-slate-900">{detail.title}</p>
                <p className="text-xs leading-5 text-slate-500">{detail.description}</p>

                {detail.action ? (
                  <Button>
                    {detail.action}
                    <ArrowRight size={12} />
                  </Button>
                ) : null}
              </div>
            ))}
          </div>
        ) : null}
      </CardContent>
    </Card>
  );
};
