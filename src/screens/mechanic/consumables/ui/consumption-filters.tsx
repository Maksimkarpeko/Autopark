import { DateField, FilterSelect, SearchField } from "@/shared/components";

import { mechanicConsumablesPageText } from "../constants/mechanic-consumables-page-text";

type ConsumptionFiltersProps = {
  search: string;
  onSearchChange: (value: string) => void;
  car: string;
  onCarChange: (value: string) => void;
  category: string;
  onCategoryChange: (value: string) => void;
};

export const ConsumptionFilters = ({
  car,
  category,
  onCarChange,
  onCategoryChange,
  onSearchChange,
  search,
}: ConsumptionFiltersProps) => {
  const text = mechanicConsumablesPageText;

  return (
    <div className="flex flex-wrap items-center gap-3">
      <SearchField
        value={search}
        onChange={onSearchChange}
        placeholder={text.searchPlaceholder}
        className="min-w-72 flex-1"
      />
      <FilterSelect
        value={car}
        options={[text.allCars, "Kia Rio", "Hyundai Solaris", "Lada Granta"]}
        onChange={onCarChange}
      />
      <FilterSelect
        value={category}
        options={[text.allCategories, "Бензин АИ-95", "Моторное масло", "Лампы"]}
        onChange={onCategoryChange}
      />
      <DateField value={text.month} className="w-36" />
    </div>
  );
};
