import { ChevronDown } from "lucide-react";

import {
  Button,
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/shared/components";

type ResultsSelectProps = {
  value: string;
  options: string[];
  onChange: (value: string) => void;
};

export const ResultsSelect = ({ onChange, options, value }: ResultsSelectProps) => {
  return (
    <DropdownMenu>
      <DropdownMenuTrigger
        render={
          <Button
            type="button"
            variant="outline"
            size="sm"
            className="w-full justify-between gap-2"
          />
        }
      >
        {value}
        <ChevronDown size={14} />
      </DropdownMenuTrigger>

      <DropdownMenuContent align="start" className="w-64">
        {options.map((option) => (
          <DropdownMenuItem key={option} onClick={() => onChange(option)}>
            {option}
          </DropdownMenuItem>
        ))}
      </DropdownMenuContent>
    </DropdownMenu>
  );
};
