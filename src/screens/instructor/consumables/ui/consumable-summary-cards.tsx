import { Droplets, Fuel, Lightbulb, Package } from "lucide-react";

import { Card, CardContent } from "@/shared/components";

import type { ConsumableSummary } from "../types/instructor-consumables-types";

const icons = {
  green: Fuel,
  blue: Droplets,
  amber: Package,
  slate: Lightbulb,
};

const iconClasses = {
  green: "bg-emerald-50 text-emerald-700",
  blue: "bg-blue-50 text-blue-700",
  amber: "bg-amber-50 text-amber-700",
  slate: "bg-slate-100 text-slate-600",
};

type ConsumableSummaryCardsProps = {
  items: ConsumableSummary[];
};

export const ConsumableSummaryCards = ({ items }: ConsumableSummaryCardsProps) => {
  return (
    <div className="grid gap-3 md:grid-cols-4">
      {items.map((item) => {
        const Icon = icons[item.tone];

        return (
          <Card key={item.name} className="border-slate-200">
            <CardContent className="flex items-start justify-between gap-3 p-4">
              <div>
                <p className="text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
                  {item.name}
                </p>
                <p className="mt-1 text-2xl font-bold text-slate-900">{item.value}</p>
                <p className="mt-1 flex items-center gap-1.5 text-xs text-slate-500">
                  <span className="size-1.5 rounded-full bg-current" />
                  {item.note}
                </p>
              </div>
              <span
                className={`flex size-9 shrink-0 items-center justify-center rounded-lg ${iconClasses[item.tone]}`}
              >
                <Icon size={17} />
              </span>
            </CardContent>
          </Card>
        );
      })}
    </div>
  );
};
