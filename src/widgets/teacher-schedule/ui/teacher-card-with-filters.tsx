import { ChevronDown } from "lucide-react";

import {
  Button,
  Card,
  CardContent,
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
  TabsFilters,
} from "@/shared/components";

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
  activeTab,
  setActiveTab,
  groups,
  activeGroup,
  setActiveGroup,
}: CardWithFiltersProps) {
  const activeGroupLabel =
    groups.find((group) => group.id === activeGroup)?.label ?? teacherScheduleText.allGroups;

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

          <DropdownMenu>
            <DropdownMenuTrigger
              render={<Button type="button" variant="outline" size="sm" className="gap-2" />}
            >
              {activeGroupLabel}
              <ChevronDown size={14} />
            </DropdownMenuTrigger>

            <DropdownMenuContent align="end" className="w-64">
              <DropdownMenuItem onClick={() => setActiveGroup("all")}>
                {teacherScheduleText.allGroups}
              </DropdownMenuItem>

              {groups.map((group) => (
                <DropdownMenuItem key={group.id} onClick={() => setActiveGroup(group.id)}>
                  {group.label}
                </DropdownMenuItem>
              ))}
            </DropdownMenuContent>
          </DropdownMenu>
        </div>
      </CardContent>
    </Card>
  );
}
