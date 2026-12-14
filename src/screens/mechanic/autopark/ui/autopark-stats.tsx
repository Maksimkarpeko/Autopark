import { Car, CheckCircle2, Clock3, Wrench } from "lucide-react";

import { StatCard } from "@/shared/components";

import { mechanicAutoparkData } from "../constants/mechanic-autopark-data";
import { mechanicAutoparkPageText } from "../constants/mechanic-autopark-page-text";

export const AutoparkStats = () => {
  const { total, available, service, repair } = mechanicAutoparkData.stats;
  const text = mechanicAutoparkPageText.stats;

  return (
    <div className="grid gap-3 md:grid-cols-4">
      <StatCard label={text.total} value={total.value} note={total.note} icon={Car} />
      <StatCard
        label={text.available}
        value={available.value}
        note={available.note}
        icon={CheckCircle2}
        tone="success"
      />
      <StatCard
        label={text.service}
        value={service.value}
        note={service.note}
        icon={Clock3}
        tone="warning"
      />
      <StatCard
        label={text.repair}
        value={repair.value}
        note={repair.note}
        icon={Wrench}
        tone="danger"
      />
    </div>
  );
};
