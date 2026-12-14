import { Card, CardContent, FilterSelect, TabsFilters } from "@/shared/components";

import { lessonPeriodFilters } from "../constants/teacher-schedule";
import { teacherScheduleText } from "../constants/teacher-schedule-text";

export type TeacherGroupOption = {
  id: string;
  label: string;
};

type CardWithFiltersProps = {
  activeTab: string;
  setActiveTab: (value: string) => void;
  groups: TeacherGroupOption[];
  activeGroup: string;
  setActiveGroup: (value: string) => void;
};

export function CardWithFilters({
  activeGroup,
  activeTab,
  groups,
  setActiveGroup,
  setActiveTab,
}: CardWithFiltersProps) {
  const activeGroupLabel =
    groups.find((group) => group.id === activeGroup)?.label ?? teacherScheduleText.allGroups;
  const options = [teacherScheduleText.allGroups, ...groups.map((group) => group.label)];

  const handleGroupChange = (label: string) => {
    if (label === teacherScheduleText.allGroups) {
      setActiveGroup("all");
      return;
    }

    const group = groups.find((item) => item.label === label);
    if (group) {
      setActiveGroup(group.id);
    }
  };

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
            {teacherScheduleText.groupFilterLabel}
          </span>

          <FilterSelect
            value={activeGroupLabel}
            options={options}
            onChange={handleGroupChange}
            align="end"
            className="w-64"
          />
        </div>
      </CardContent>
    </Card>
  );
}
