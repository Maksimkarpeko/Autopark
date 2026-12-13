import { Card, CardContent, CardHeader, CardTitle } from "@/shared/components";

import type { ConsumableRecord } from "../types/instructor-consumables-types";

import { instructorConsumablesData } from "../constants/instructor-consumables-data";
import { instructorConsumablesPageText } from "../constants/instructor-consumables-page-text";

type ConsumablesHistoryTableProps = {
  records: ConsumableRecord[];
};

export const ConsumablesHistoryTable = ({ records }: ConsumablesHistoryTableProps) => {
  const text = instructorConsumablesPageText.history;

  return (
    <Card>
      <CardHeader className="grid-cols-[1fr_auto] items-center">
        <CardTitle className="flex flex-wrap items-center gap-2 text-sm font-semibold text-slate-900">
          {text.title}
          <span className="rounded bg-slate-100 px-2 py-0.5 text-xs font-medium text-slate-600">
            {records.length} {instructorConsumablesPageText.history.countLabel}
          </span>
        </CardTitle>
        <span className="text-xs text-slate-500">{text.sorting}</span>
      </CardHeader>

      <CardContent className="px-0 pb-0">
        <div className="overflow-x-auto">
          <table className="w-full min-w-200 border-collapse text-left">
            <thead>
              <tr className="bg-slate-50">
                <th className="px-4 py-2.5 text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
                  {text.columns.material}
                </th>
                <th className="px-4 py-2.5 text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
                  {text.columns.amount}
                </th>
                <th className="px-4 py-2.5 text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
                  {text.columns.date}
                </th>
                <th className="px-4 py-2.5 text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
                  {text.columns.mileage}
                </th>
                <th className="px-4 py-2.5 text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
                  {text.columns.comment}
                </th>
              </tr>
            </thead>
            <tbody>
              {records.map((record) => (
                <tr key={record.id} className="border-t align-top text-sm">
                  <td className="px-4 py-3">
                    <p className="font-medium text-slate-900">{record.material}</p>
                    <p className="mt-1 text-xs text-slate-500">{record.detail}</p>
                  </td>
                  <td className="px-4 py-3 font-semibold text-emerald-700">{record.amount}</td>
                  <td className="whitespace-pre-line px-4 py-3 text-xs text-slate-600">
                    {record.date}
                  </td>
                  <td className="px-4 py-3 text-xs text-slate-600">{record.mileage}</td>
                  <td className="px-4 py-3 text-xs text-slate-500">{record.comment}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </CardContent>

      <CardContent className="bg-slate-50 text-xs text-slate-500">
        <p>{instructorConsumablesData.mileageNote}</p>
        <p>{instructorConsumablesData.sectorNote}</p>
      </CardContent>
    </Card>
  );
};
