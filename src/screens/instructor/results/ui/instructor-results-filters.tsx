import { Calendar, ChevronDown, Plus, Search } from "lucide-react";

import {
  Button,
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
  Input,
} from "@/shared/components";

import { instructorResultsPageText } from "../constants/instructor-results-page-text";

type InstructorResultsFiltersProps = {
  search: string;
  onSearchChange: (value: string) => void;
  group: string;
  onGroupChange: (value: string) => void;
  result: string;
  onResultChange: (value: string) => void;
};

export const InstructorResultsFilters = ({
  group,
  onGroupChange,
  onResultChange,
  onSearchChange,
  result,
  search,
}: InstructorResultsFiltersProps) => {
  const text = instructorResultsPageText.filters;

  return (
    <div className="grid gap-3 md:grid-cols-5">
      <div className="relative md:col-span-2">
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
          {group}
          <ChevronDown size={14} />
        </DropdownMenuTrigger>
        <DropdownMenuContent align="start" className="w-56">
          {[text.allGroups, "Группа 24-В", "Группа 24-С", "Группа 24-А"].map((item) => (
            <DropdownMenuItem key={item} onClick={() => onGroupChange(item)}>
              {item}
            </DropdownMenuItem>
          ))}
        </DropdownMenuContent>
      </DropdownMenu>

      <div className="relative">
        <Calendar size={15} className="absolute left-3 top-1/2 -translate-y-1/2 text-slate-400" />
        <Input readOnly value={text.date} className="pl-9" />
      </div>

      <DropdownMenu>
        <DropdownMenuTrigger
          render={
            <Button type="button" variant="outline" size="sm" className="justify-between gap-2" />
          }
        >
          {result}
          <ChevronDown size={14} />
        </DropdownMenuTrigger>
        <DropdownMenuContent align="start" className="w-56">
          {[text.allResults, "ЗАЧЁТ", "ТРЕБУЕТСЯ ДОРАБОТКА", "РЕЗУЛЬТАТ НЕ ВНЕСЁН"].map((item) => (
            <DropdownMenuItem key={item} onClick={() => onResultChange(item)}>
              {item}
            </DropdownMenuItem>
          ))}
        </DropdownMenuContent>
      </DropdownMenu>

      <Button
        type="button"
        className="gap-2 bg-emerald-800 text-white hover:bg-emerald-900 md:col-start-5"
      >
        <Plus size={14} />
        {text.addResult}
      </Button>
    </div>
  );
};
