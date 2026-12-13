import { ChevronDown } from "lucide-react";
import { useState } from "react";

import {
  Button,
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/shared/components";

import { teacherExamsPageText } from "../constants/teacher-exams-page-text";

type ErrorSelectProps = {
  value: string;
};

export const ErrorSelect = ({ value }: ErrorSelectProps) => {
  const [selected, setSelected] = useState<string>(value);

  return (
    <DropdownMenu>
      <DropdownMenuTrigger
        render={
          <Button
            type="button"
            size="xs"
            variant="outline"
            className="w-full justify-between gap-2"
          />
        }
      >
        {selected}
        <ChevronDown size={12} />
      </DropdownMenuTrigger>

      <DropdownMenuContent align="start" className="w-40">
        {teacherExamsPageText.table.errorOptions.map((option) => (
          <DropdownMenuItem key={option} onClick={() => setSelected(option)}>
            {option}
          </DropdownMenuItem>
        ))}
      </DropdownMenuContent>
    </DropdownMenu>
  );
};
