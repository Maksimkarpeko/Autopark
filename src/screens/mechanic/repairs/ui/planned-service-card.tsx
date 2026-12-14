import { CalendarDays, Car } from "lucide-react";

import { Button, Card, CardContent, CardHeader, CardTitle } from "@/shared/components";

import type { PlannedService } from "../types/mechanic-repairs-types";

import { mechanicRepairsPageText } from "../constants/mechanic-repairs-page-text";

type PlannedServiceCardProps = {
  items: PlannedService[];
};

export const PlannedServiceCard = ({ items }: PlannedServiceCardProps) => {
  const text = mechanicRepairsPageText.planned;

  return (
    <Card>
      <CardHeader className="grid-cols-[1fr_auto] items-center">
        <CardTitle className="flex items-center gap-2 text-sm font-semibold text-slate-900">
          <CalendarDays size={16} className="text-emerald-700" />
          {text.title}
        </CardTitle>
        <span className="text-xs text-slate-500">{text.threshold}</span>
      </CardHeader>

      <CardContent className="space-y-0 px-0 py-0">
        {items.map((item) => (
          <div
            key={item.id}
            className="flex flex-wrap items-center justify-between gap-3 border-t border-slate-100 p-4"
          >
            <div className="flex items-center gap-3">
              <div className="flex size-10 shrink-0 items-center justify-center rounded-lg bg-emerald-50 text-emerald-700">
                <Car size={18} />
              </div>
              <div>
                <p className="font-semibold text-slate-900">
                  {item.vehicle}{" "}
                  <span className="font-mono text-xs text-slate-500">{item.plate}</span>
                </p>
                <p className="text-xs text-amber-700">{item.remaining}</p>
              </div>
            </div>

            <div className="flex items-center gap-4">
              <span className="text-xs text-slate-600">
                {text.record}: {item.date}
              </span>
              <Button type="button" size="sm" variant="outline">
                {text.order}
              </Button>
            </div>
          </div>
        ))}
      </CardContent>
    </Card>
  );
};
