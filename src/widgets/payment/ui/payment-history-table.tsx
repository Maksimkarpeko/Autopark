import { History } from "lucide-react";

import { PaymentHistoryRow } from "@/entities/payment";
import { Card, CardContent, CardFooter, CardHeader, CardTitle } from "@/shared/components";

import type { PaymentSummary, PaymentTransaction } from "@/entities/payment";

import { paymentTableText } from "../constants/payment-table-text";

type PaymentHistoryTableProps = {
  transactions: PaymentTransaction[];
  summary: PaymentSummary;
};

export const PaymentHistoryTable = ({ summary, transactions }: PaymentHistoryTableProps) => {
  return (
    <Card>
      <CardHeader className="grid-cols-[1fr_auto] items-center">
        <CardTitle className="flex items-center gap-2 text-sm font-semibold text-slate-900">
          <History size={16} className="text-emerald-700" />
          {paymentTableText.title}
        </CardTitle>

        <span className="text-right text-[0.65rem] font-medium uppercase tracking-wide text-slate-500">
          {paymentTableText.transactionsCount} {transactions.length}
        </span>
      </CardHeader>

      <CardContent className="px-0 pb-0">
        <div className="overflow-x-auto">
          <table className="w-full min-w-225 border-collapse text-left">
            <thead>
              <tr className="bg-slate-50">
                <th className="px-4 py-2.5 text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
                  {paymentTableText.columns.dateTime}
                </th>
                <th className="px-4 py-2.5 text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
                  {paymentTableText.columns.transaction}
                </th>
                <th className="px-4 py-2.5 text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
                  {paymentTableText.columns.purpose}
                </th>
                <th className="px-4 py-2.5 text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
                  {paymentTableText.columns.method}
                </th>
                <th className="px-4 py-2.5 text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
                  {paymentTableText.columns.amount}
                </th>
                <th className="px-4 py-2.5 text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
                  {paymentTableText.columns.status}
                </th>
                <th className="px-4 py-2.5 text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
                  {paymentTableText.columns.document}
                </th>
              </tr>
            </thead>
            <tbody>
              {transactions.map((transaction) => (
                <PaymentHistoryRow key={transaction.id} transaction={transaction} />
              ))}
            </tbody>
          </table>
        </div>
      </CardContent>

      <CardFooter className="flex-wrap items-center justify-end gap-3 text-xs text-slate-500">
        <span>
          {paymentTableText.totalPaid}{" "}
          <b className="font-semibold text-emerald-700">{summary.paidAmount}</b>
        </span>
        <span className="text-slate-300">•</span>
        <span>
          {paymentTableText.totalDue}{" "}
          <b className="font-semibold text-slate-900">{summary.totalPrice}</b>
        </span>
      </CardFooter>
    </Card>
  );
};
