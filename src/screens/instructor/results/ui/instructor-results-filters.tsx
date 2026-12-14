import { Plus } from "lucide-react";

import { Button, DateField, FilterSelect, SearchField } from "@/shared/components";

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
      <SearchField
        value={search}
        onChange={onSearchChange}
        placeholder={text.searchPlaceholder}
        className="md:col-span-2"
      />
      <FilterSelect
        value={group}
        options={[text.allGroups, "Группа 24-В", "Группа 24-С", "Группа 24-А"]}
        onChange={onGroupChange}
      />
      <DateField value={text.date} />
      <FilterSelect
        value={result}
        options={[text.allResults, "ЗАЧЁТ", "ТРЕБУЕТСЯ ДОРАБОТКА", "РЕЗУЛЬТАТ НЕ ВНЕСЁН"]}
        onChange={onResultChange}
      />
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
