import type { TabsFilterItem } from "@/shared/components";

export const lessonPeriodFilters: TabsFilterItem[] = [
  { id: "upcoming", label: "Ближайшие занятия" },
  { id: "past", label: "Прошедшие занятия" },
  { id: "archive", label: "Полный архив" },
];

export const lessonTypeFilters: TabsFilterItem[] = [
  { id: "all", label: "Все типы" },
  { id: "theory", label: "Теория" },
  { id: "practice", label: "Практика" },
];
