import { Plus } from "lucide-react";

import { Button, FilterSelect, SearchField } from "@/shared/components";

import { mechanicAutoparkPageText } from "../constants/mechanic-autopark-page-text";

type AutoparkFiltersProps = {
  search: string;
  onSearchChange: (value: string) => void;
  status: string;
  onStatusChange: (value: string) => void;
  transmission: string;
  onTransmissionChange: (value: string) => void;
};

export const AutoparkFilters = ({
  onSearchChange,
  onStatusChange,
  onTransmissionChange,
  search,
  status,
  transmission,
}: AutoparkFiltersProps) => {
  const text = mechanicAutoparkPageText;

  return (
    <div className="flex flex-wrap items-center justify-between gap-3">
      <div className="flex flex-1 flex-wrap items-center gap-3">
        <SearchField
          value={search}
          onChange={onSearchChange}
          placeholder={text.searchPlaceholder}
          className="min-w-64"
        />
        <FilterSelect
          value={status}
          options={[text.allStatuses, "На линии", "Плановое ТО", "В ремонте"]}
          onChange={onStatusChange}
        />
        <FilterSelect
          value={transmission}
          options={[text.allTransmissions, "МКПП", "АКПП"]}
          onChange={onTransmissionChange}
        />
      </div>

      <Button type="button" className="gap-2 bg-emerald-800 text-white hover:bg-emerald-900">
        <Plus size={15} />
        {text.addVehicle}
      </Button>
    </div>
  );
};
