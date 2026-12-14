import { RefreshCw } from "lucide-react";

import { Button, DateField, FilterSelect, SearchField } from "@/shared/components";

import { instructorConsumablesPageText } from "../constants/instructor-consumables-page-text";

type ConsumablesFiltersProps = {
  search: string;
  onSearchChange: (value: string) => void;
  material: string;
  onMaterialChange: (value: string) => void;
  materials: string[];
};

export const ConsumablesFilters = ({
  material,
  materials,
  onMaterialChange,
  onSearchChange,
  search,
}: ConsumablesFiltersProps) => {
  const text = instructorConsumablesPageText;

  return (
    <div className="grid gap-3 md:grid-cols-4">
      <SearchField value={search} onChange={onSearchChange} placeholder={text.searchPlaceholder} />
      <DateField value={text.date} />
      <FilterSelect value={material} options={materials} onChange={onMaterialChange} />
      <Button type="button" variant="outline" className="gap-2">
        <RefreshCw size={14} />
      </Button>
    </div>
  );
};
