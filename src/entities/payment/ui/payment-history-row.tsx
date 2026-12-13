import { CreditCard, Download } from "lucide-react";

import { Button } from "@/shared/components";

import type { PaymentTransaction } from "../types/payment-types";

import { paymentText } from "../constants/payment-text";

import { PaymentStatusPill } from "./payment-status-pill";

type PaymentHistoryRowProps = {
  transaction: PaymentTransaction;
};

export const PaymentHistoryRow = ({ transaction }: PaymentHistoryRowProps) => {
  const isPending = transaction.status === "pending";

  return (
    <tr className="border-t align-top">
      <td className="px-4 py-3 whitespace-nowrap">
        <p className="text-xs font-semibold text-slate-900">{transaction.date}</p>
        <p className="text-xs text-slate-500">
          {transaction.time ?? paymentText.scheduleFallback}
        </p>
      </td>

      <td className="px-4 py-3">
        <p className="font-mono text-xs text-slate-700">
          {transaction.transactionId ?? paymentText.emptyValue}
        </p>
      </td>

      <td className="px-4 py-3">
        <p className="text-sm font-medium text-slate-900">{transaction.purpose}</p>
        <p className="mt-1 text-xs text-slate-500">{transaction.purposeDetail}</p>
      </td>

      <td className="px-4 py-3">
        <div className="flex items-center gap-1.5 text-xs text-slate-700">
          <CreditCard size={13} className="shrink-0 text-slate-400" />
          {transaction.method}
        </div>
      </td>

      <td className="px-4 py-3 text-sm font-semibold whitespace-nowrap text-slate-900">
        {transaction.amount}
      </td>

      <td className="px-4 py-3">
        <PaymentStatusPill status={transaction.status} />
      </td>

      <td className="px-4 py-3">
        <Button type="button" variant="outline" size="xs" className="gap-1.5 text-xs">
          {isPending ? <CreditCard /> : <Download />}
          {isPending ? paymentText.payStage : paymentText.receiptPdf}
        </Button>
      </td>
    </tr>
  );
};
