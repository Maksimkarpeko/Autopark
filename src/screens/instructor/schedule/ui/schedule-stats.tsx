import { CalendarDays, CheckCircle2, ClipboardList, Gauge } from "lucide-react";

import { StatCard } from "@/shared/components";

import { instructorScheduleData } from "../constants/instructor-schedule-data";
import { instructorSchedulePageText } from "../constants/instructor-schedule-page-text";

export const ScheduleStats = () => {
  const { plan, conducted, planned, mileage } = instructorScheduleData.stats;
  const text = instructorSchedulePageText.stats;

  return (
    <div className="grid gap-3 md:grid-cols-4">
      <StatCard label={text.plan} value={plan.value} note={plan.note} icon={ClipboardList} />
      <StatCard
        label={text.conducted}
        value={conducted.value}
        note={conducted.note}
        icon={CheckCircle2}
        tone="success"
        progress={conducted.percent}
      />
      <StatCard
        label={text.planned}
        value={planned.value}
        note={planned.note}
        icon={CalendarDays}
        tone="info"
      />
      <StatCard
        label={text.mileage}
        value={mileage.value}
        note={mileage.note}
        icon={Gauge}
        tone="warning"
      />
    </div>
  );
};
