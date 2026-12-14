import { CheckCircle2, ClipboardList, Wrench } from "lucide-react";

import { StatCard } from "@/shared/components";

import { mechanicRepairsData } from "../constants/mechanic-repairs-data";
import { mechanicRepairsPageText } from "../constants/mechanic-repairs-page-text";

export const RepairsStats = () => {
  const { incoming, planned, completed } = mechanicRepairsData.stats;
  const text = mechanicRepairsPageText.stats;

  return (
    <div className="grid gap-3 md:grid-cols-3">
      <StatCard
        label={text.incoming}
        value={incoming.value}
        note={incoming.note}
        icon={ClipboardList}
        tone="warning"
      />
      <StatCard
        label={text.planned}
        value={planned.value}
        note={planned.note}
        icon={Wrench}
        tone="success"
      />
      <StatCard
        label={text.completed}
        value={completed.value}
        note={completed.note}
        icon={CheckCircle2}
        tone="info"
      />
    </div>
  );
};
