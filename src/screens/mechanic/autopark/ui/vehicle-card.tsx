import { Badge, Button, Card, CardContent } from "@/shared/components";

import type { Vehicle } from "../types/mechanic-autopark-types";

import { mechanicAutoparkData } from "../constants/mechanic-autopark-data";
import { mechanicAutoparkPageText } from "../constants/mechanic-autopark-page-text";

type VehicleCardProps = {
  vehicle: Vehicle;
};

export const VehicleCard = ({ vehicle }: VehicleCardProps) => {
  const text = mechanicAutoparkPageText.card;
  const details = mechanicAutoparkData.card;

  const rows = [
    { label: text.vin, value: details.vin },
    { label: text.sts, value: details.sts },
    { label: text.pedals, value: details.pedals, accent: true },
    { label: text.lastService, value: details.lastService },
    { label: text.planService, value: details.planService },
    { label: text.autodrome, value: details.autodrome },
  ];

  return (
    <Card className="border-slate-200">
      <CardContent className="space-y-4 p-4">
        <div className="flex items-start justify-between gap-2">
          <div>
            <h3 className="text-base font-bold text-slate-900">{text.title}</h3>
            <p className="mt-1 font-semibold text-slate-900">{vehicle.model}</p>
            <p className="text-xs text-slate-500">
              {vehicle.plate} • {vehicle.category} ({vehicle.transmission})
            </p>
          </div>
          <Badge variant="secondary" className="bg-emerald-100 text-emerald-800">
            {vehicle.status}
          </Badge>
        </div>

        <div className="grid grid-cols-2 gap-2">
          <div className="rounded-lg bg-slate-50 p-3">
            <p className="text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
              {text.year}
            </p>
            <p className="text-lg font-bold text-slate-900">{details.year}</p>
          </div>
          <div className="rounded-lg bg-slate-50 p-3">
            <p className="text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
              {text.mileage}
            </p>
            <p className="text-lg font-bold text-slate-900">{vehicle.mileage}</p>
          </div>
        </div>

        <div className="space-y-2 text-xs">
          {rows.map((row) => (
            <div
              key={row.label}
              className="flex items-center justify-between gap-3 border-b border-slate-100 pb-2 last:border-b-0"
            >
              <span className="text-slate-500">{row.label}</span>
              <span className={row.accent ? "text-emerald-700" : "text-slate-900"}>
                {row.value}
              </span>
            </div>
          ))}
        </div>

        <div className="space-y-2">
          <Button
            type="button"
            className="w-full gap-2 bg-emerald-800 text-white hover:bg-emerald-900"
          >
            <span>🔧</span>
            {text.assign}
          </Button>
          <Button type="button" variant="outline" className="w-full gap-2">
            <span>🕘</span>
            {text.history}
          </Button>
        </div>
      </CardContent>
    </Card>
  );
};
