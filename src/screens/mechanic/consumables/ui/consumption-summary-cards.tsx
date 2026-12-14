import { Droplets, Fuel, Package, Wrench } from "lucide-react";

import { StatCard } from "@/shared/components";

import type { ConsumptionSummary } from "../types/mechanic-consumables-types";
import type { StatusTone } from "@/shared/components";

const icons = {
  green: Fuel,
  amber: Wrench,
  blue: Droplets,
  slate: Package,
};

const tones: Record<ConsumptionSummary["tone"], StatusTone> = {
  green: "success",
  amber: "warning",
  blue: "info",
  slate: "default",
};

type ConsumptionSummaryCardsProps = {
  items: ConsumptionSummary[];
};

export const ConsumptionSummaryCards = ({ items }: ConsumptionSummaryCardsProps) => {
  return (
    <div className="grid gap-3 md:grid-cols-4">
      {items.map((item) => (
        <StatCard
          key={item.name}
          label={item.name}
          value={item.value}
          note={item.note}
          icon={icons[item.tone]}
          tone={tones[item.tone]}
        />
      ))}
    </div>
  );
};
