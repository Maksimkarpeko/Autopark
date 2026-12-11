import { Card, CardContent, TabsFilters } from "@/shared/components";

import { lessonPeriodFilters, lessonTypeFilters } from "../constants/teacher-schedule";
import { teacherScheduleText } from "../constants/teacher-schedule-text";

type CardWithFiltersProps = {
  activeTab: string;
  setActiveTab: (value: string) => void;
  activeFilter: string;
  setActiveFilter: (value: string) => void;
};

export function CardWithFilters({
  activeTab,
  setActiveTab,
  activeFilter,
  setActiveFilter,
}: CardWithFiltersProps) {
  return (
    <Card className="border-slate-200">
      <CardContent className="flex flex-col justify-between gap-3 p-4 lg:flex-row lg:items-center">
        <TabsFilters
          activeItem={activeTab}
          items={lessonPeriodFilters}
          onChange={setActiveTab}
          variant="white"
        />

        <div className="flex flex-wrap items-center gap-2">
          <span className="text-xs font-medium text-muted-foreground">
            {teacherScheduleText.groupLabel}
          </span>

          <TabsFilters
            activeItem={activeFilter}
            items={lessonTypeFilters}
            onChange={setActiveFilter}
            variant="green"
          />
        </div>
      </CardContent>
    </Card>
  );
}
