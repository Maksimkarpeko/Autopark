import { BarChart3, BookOpen, Clock3 } from "lucide-react";

import { StatCard } from "@/shared/components";

import { teacherResultsData } from "../constants/teacher-results-data";
import { teacherResultsPageText } from "../constants/teacher-results-page-text";

export const SummaryCards = () => {
  const { performance, cuts, retakes } = teacherResultsData.stats;
  const text = teacherResultsPageText.stats;

  return (
    <div className="grid gap-3 md:grid-cols-3">
      <StatCard
        label={text.qualityLabel}
        title={text.performanceTitle}
        value={performance.value}
        change={`↗ ${performance.change}`}
        note={performance.note}
        icon={BarChart3}
        progress={performance.progress}
      />
      <StatCard
        label={text.cutsLabel}
        title={text.cutsTitle}
        value={cuts.value}
        note={`${cuts.unit} • ${cuts.note}`}
        icon={BookOpen}
        tone="info"
        progress={cuts.progress}
      />
      <StatCard
        label={text.retakesLabel}
        title={text.retakesTitle}
        value={retakes.value}
        note={`${retakes.unit} • ${retakes.note}`}
        icon={Clock3}
        tone="danger"
        progress={25}
      />
    </div>
  );
};
