import {
  Button,
  Card,
  CardContent,
  CardHeader,
  CardTitle,
  TableHeadCell,
} from "@/shared/components";

import type { ConsumptionEntry } from "../types/mechanic-consumables-types";

import { mechanicConsumablesData } from "../constants/mechanic-consumables-data";
import { mechanicConsumablesPageText } from "../constants/mechanic-consumables-page-text";

type ConsumptionJournalProps = {
  entries: ConsumptionEntry[];
};

export const ConsumptionJournal = ({ entries }: ConsumptionJournalProps) => {
  const text = mechanicConsumablesPageText.journal;

  return (
    <Card>
      <CardHeader className="grid-cols-[1fr_auto] items-center">
        <CardTitle className="text-sm font-semibold text-slate-900">{text.title}</CardTitle>
        <span className="text-xs text-slate-500">
          {text.shown} {entries.length} {text.of} {mechanicConsumablesData.entries.length}{" "}
          {text.records}
        </span>
      </CardHeader>

      <CardContent className="px-0 pb-0">
        <div className="overflow-x-auto">
          <table className="w-full min-w-325 border-collapse text-left">
            <thead>
              <tr className="bg-slate-50">
                <TableHeadCell>{text.columns.date}</TableHeadCell>
                <TableHeadCell>{text.columns.vehicle}</TableHeadCell>
                <TableHeadCell>{text.columns.responsible}</TableHeadCell>
                <TableHeadCell>{text.columns.material}</TableHeadCell>
                <TableHeadCell>{text.columns.amount}</TableHeadCell>
                <TableHeadCell>{text.columns.mileage}</TableHeadCell>
                <TableHeadCell>{text.columns.comment}</TableHeadCell>
              </tr>
            </thead>
            <tbody>
              {entries.map((entry) => (
                <tr key={entry.id} className="border-t align-top text-sm">
                  <td className="px-4 py-3 text-xs text-slate-600">{entry.date}</td>
                  <td className="px-4 py-3">
                    <p className="font-semibold text-slate-900">{entry.vehicle}</p>
                    <p className="font-mono text-xs text-slate-500">{entry.plate}</p>
                  </td>
                  <td className="px-4 py-3 text-xs text-slate-600">{entry.responsible}</td>
                  <td className="px-4 py-3 text-slate-700">{entry.material}</td>
                  <td className="px-4 py-3 font-semibold text-emerald-700">{entry.amount}</td>
                  <td className="px-4 py-3 text-xs text-slate-600">{entry.mileage}</td>
                  <td className="px-4 py-3 text-xs text-slate-500">{entry.comment}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </CardContent>

      <CardContent className="flex flex-wrap items-center justify-end gap-2 bg-slate-50 text-xs">
        <Button type="button" size="xs" variant="outline">
          {text.previous}
        </Button>
        <span className="flex size-6 items-center justify-center rounded bg-emerald-800 text-white">
          1
        </span>
        <Button type="button" size="xs" variant="outline">
          2
        </Button>
        <Button type="button" size="xs" variant="outline">
          3
        </Button>
        <span>вЂ¦</span>
        <Button type="button" size="xs" variant="outline">
          7
        </Button>
        <Button type="button" size="xs" variant="outline">
          {text.next}
        </Button>
      </CardContent>
    </Card>
  );
};
