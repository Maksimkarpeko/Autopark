import { ChevronDown, RotateCcw, Search } from "lucide-react";

import {
  Button,
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
  Input,
} from "@/shared/components";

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
      <div className="relative">
        <Search size={15} className="absolute left-3 top-1/2 -translate-y-1/2 text-slate-400" />
        <Input
          value={search}
          onChange={(event) => onSearchChange(event.target.value)}
          placeholder={text.searchPlaceholder}
          className="pl-9"
        />
      </div>

      <DropdownMenu>
        <DropdownMenuTrigger
          render={
            <Button type="button" variant="outline" size="sm" className="justify-between gap-2" />
          }
        >
          {text.statusLabel} {status}
          <ChevronDown size={14} />
        </DropdownMenuTrigger>
        <DropdownMenuContent align="start" className="w-56">
          {[text.allStatuses, "ПРОВЕДЕНО", "ЗАПЛАНИРОВАНО", "ОТМЕНЕНО"].map((item) => (
            <DropdownMenuItem key={item} onClick={() => onStatusChange(item)}>
              {item}
            </DropdownMenuItem>
          ))}
        </DropdownMenuContent>
      </DropdownMenu>

      <DropdownMenu>
        <DropdownMenuTrigger
          render={
            <Button type="button" variant="outline" size="sm" className="justify-between gap-2" />
          }
        >
          {text.locationLabel} {location}
          <ChevronDown size={14} />
        </DropdownMenuTrigger>
        <DropdownMenuContent align="start" className="w-56">
          {[text.allLocations, "Автодром «Северный»", "Маршрут ГАИ № 4"].map((item) => (
            <DropdownMenuItem key={item} onClick={() => onLocationChange(item)}>
              {item}
            </DropdownMenuItem>
          ))}
        </DropdownMenuContent>
      </DropdownMenu>

      <Button type="button" variant="outline" className="gap-2">
        <RotateCcw size={14} />
        {text.reset}
      </Button>
    </div>
  );
};
