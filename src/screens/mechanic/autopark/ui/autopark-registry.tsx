import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
  StatusBadge,
  TableHeadCell,
} from "@/shared/components";

import type { Vehicle, VehicleStatus } from "../types/mechanic-autopark-types";

import { mechanicAutoparkData } from "../constants/mechanic-autopark-data";
import { mechanicAutoparkPageText } from "../constants/mechanic-autopark-page-text";

const statusTones: Record<VehicleStatus, "success" | "warning" | "danger"> = {
  "На линии": "success",
  "Плановое ТО": "warning",
  "В ремонте": "danger",
};

type AutoparkRegistryProps = {
  vehicles: Vehicle[];
  onSelect: (vehicle: Vehicle) => void;
};

export const AutoparkRegistry = ({ onSelect, vehicles }: AutoparkRegistryProps) => {
  const text = mechanicAutoparkPageText.registry;

  return (
    <Card>
      <CardHeader className="grid-cols-[1fr_auto] items-center">
        <CardTitle className="text-sm font-semibold text-slate-900">{text.title}</CardTitle>
        <span className="text-xs text-slate-500">
          {text.shown} {vehicles.length} {text.of} {mechanicAutoparkData.vehicles.length}
        </span>
      </CardHeader>

      <CardContent className="px-0 pb-0">
        <div className="overflow-x-auto">
          <table className="w-full min-w-275 border-collapse text-left">
            <thead>
              <tr className="bg-slate-50">
                <TableHeadCell>{text.columns.model}</TableHeadCell>
                <TableHeadCell>{text.columns.plate}</TableHeadCell>
                <TableHeadCell>{text.columns.category}</TableHeadCell>
                <TableHeadCell>{text.columns.mileage}</TableHeadCell>
                <TableHeadCell>{text.columns.instructor}</TableHeadCell>
                <TableHeadCell>{text.columns.nextService}</TableHeadCell>
                <TableHeadCell>{text.columns.status}</TableHeadCell>
              </tr>
            </thead>
            <tbody>
              {vehicles.map((vehicle) => (
                <tr
                  key={vehicle.id}
                  onClick={() => onSelect(vehicle)}
                  className="cursor-pointer border-t align-top text-sm hover:bg-slate-50"
                >
                  <td className="px-4 py-3 font-semibold text-slate-900">{vehicle.model}</td>
                  <td className="px-4 py-3 font-mono text-xs text-slate-600">{vehicle.plate}</td>
                  <td className="px-4 py-3 text-xs text-slate-600">
                    {vehicle.category} / {vehicle.transmission}
                  </td>
                  <td className="px-4 py-3 text-xs text-slate-600">{vehicle.mileage}</td>
                  <td className="px-4 py-3 text-xs text-slate-600">{vehicle.instructor}</td>
                  <td className="px-4 py-3 text-xs text-slate-600">{vehicle.nextService}</td>
                  <td className="px-4 py-3">
                    <StatusBadge tone={statusTones[vehicle.status]}>
                      {vehicle.status}
                    </StatusBadge>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </CardContent>
    </Card>
  );
};
