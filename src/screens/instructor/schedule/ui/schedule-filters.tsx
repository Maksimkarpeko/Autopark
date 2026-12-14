import { RotateCcw } from "lucide-react";

import { Button, FilterSelect, SearchField } from "@/shared/components";

import { instructorSchedulePageText } from "../constants/instructor-schedule-page-text";

type ScheduleFiltersProps = {
  search: string;
  onSearchChange: (value: string) => void;
  status: string;
  onStatusChange: (value: string) => void;
  location: string;
  onLocationChange: (value: string) => void;
};

export const ScheduleFilters = ({
  location,
  onLocationChange,
  onSearchChange,
  onStatusChange,
  search,
  status,
}: ScheduleFiltersProps) => {
  const text = instructorSchedulePageText;

  return (
    <div className="grid gap-3 md:grid-cols-4">
      <SearchField value={search} onChange={onSearchChange} placeholder={text.searchPlaceholder} />
      <FilterSelect
        value={`${text.statusLabel} ${status}`}
        options={[text.allStatuses, "ПРОВЕДЕНО", "ЗАПЛАНИРОВАНО", "ОТМЕНЕНО"]}
        onChange={onStatusChange}
      />
      <FilterSelect
        value={`${text.locationLabel} ${location}`}
        options={[text.allLocations, "Автодром «Северный»", "Маршрут ГАИ № 4"]}
        onChange={onLocationChange}
      />
      <Button type="button" variant="outline" className="gap-2">
        <RotateCcw size={14} />
        {text.reset}
      </Button>
    </div>
  );
};
