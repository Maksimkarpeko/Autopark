import { Calendar, ChevronDown, RefreshCw, Search } from "lucide-react";

import {
  Button,
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
  Input,
} from "@/shared/components";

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
      <div className="relative">
        <Search size={15} className="absolute left-3 top-1/2 -translate-y-1/2 text-slate-400" />
        <Input
          value={search}
          onChange={(event) => onSearchChange(event.target.value)}
          placeholder={text.searchPlaceholder}
          className="pl-9"
        />
      </div>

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
          {material}
          <ChevronDown size={14} />
        </DropdownMenuTrigger>
        <DropdownMenuContent align="start" className="w-56">
          {materials.map((item) => (
            <DropdownMenuItem key={item} onClick={() => onMaterialChange(item)}>
              {item}
            </DropdownMenuItem>
          ))}
        </DropdownMenuContent>
      </DropdownMenu>

      <Button type="button" variant="outline" className="gap-2">
        <RefreshCw size={14} />
      </Button>
    </div>
  );
};
