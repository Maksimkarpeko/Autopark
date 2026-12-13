import { Calendar, Search } from "lucide-react";

import { Input } from "@/shared/components";

import { teacherResultsPageText } from "../constants/teacher-results-page-text";

import { ResultsSelect } from "./results-select";

type ResultsFiltersProps = {
  search: string;
  onSearchChange: (value: string) => void;
  group: string;
  onGroupChange: (value: string) => void;
  checkType: string;
  onCheckChange: (value: string) => void;
  groups: string[];
  checkTypes: string[];
};

export const ResultsFilters = ({
  checkType,
  checkTypes,
  group,
  groups,
  onCheckChange,
  onGroupChange,
  onSearchChange,
  search,
}: ResultsFiltersProps) => {
  const text = teacherResultsPageText.filters;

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

      <ResultsSelect value={group} options={groups} onChange={onGroupChange} />
      <ResultsSelect value={checkType} options={checkTypes} onChange={onCheckChange} />

      <div className="relative">
        <Calendar size={15} className="absolute left-3 top-1/2 -translate-y-1/2 text-slate-400" />
        <Input readOnly value={text.date} className="pl-9" />
      </div>
    </div>
  );
};
