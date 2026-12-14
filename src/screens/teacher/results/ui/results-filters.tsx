import { DateField, SearchField } from "@/shared/components";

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
      <SearchField value={search} onChange={onSearchChange} placeholder={text.searchPlaceholder} />
      <ResultsSelect value={group} options={groups} onChange={onGroupChange} />
      <ResultsSelect value={checkType} options={checkTypes} onChange={onCheckChange} />
      <DateField value={text.date} />
    </div>
  );
};
