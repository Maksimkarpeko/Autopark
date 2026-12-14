import { CheckCircle2, Clock3, UserCheck } from "lucide-react";

import { StatCard } from "@/shared/components";

import { instructorResultsData } from "../constants/instructor-results-data";
import { instructorResultsPageText } from "../constants/instructor-results-page-text";

export const InstructorResultsStats = () => {
  const { hours, mastery, exam } = instructorResultsData.stats;
  const text = instructorResultsPageText.stats;

  return (
    <div className="grid gap-3 md:grid-cols-3">
      <StatCard
        label={text.hours}
        value={hours.value}
        note={hours.note}
        icon={Clock3}
        change={hours.change}
        tone="success"
      />
      <StatCard
        label={text.mastery}
        value={mastery.value}
        note={mastery.note}
        icon={CheckCircle2}
        change={mastery.change}
        tone="success"
      />
      <StatCard
        label={text.exam}
        value={exam.value}
        note={exam.note}
        icon={UserCheck}
        tone="warning"
      />
    </div>
  );
};
