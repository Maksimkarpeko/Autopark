import { Droplets, Fuel, Lightbulb, Package } from "lucide-react";

import { StatCard } from "@/shared/components";

import type { ConsumableSummary } from "../types/instructor-consumables-types";
import type { StatusTone } from "@/shared/components";

const icons = {
  green: Fuel,
  blue: Droplets,
  amber: Package,
  slate: Lightbulb,
};

const tones: Record<ConsumableSummary["tone"], StatusTone> = {
  green: "success",
  blue: "info",
  amber: "warning",
  slate: "default",
};

type ConsumableSummaryCardsProps = {
  items: ConsumableSummary[];
};

export const ConsumableSummaryCards = ({ items }: ConsumableSummaryCardsProps) => {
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
