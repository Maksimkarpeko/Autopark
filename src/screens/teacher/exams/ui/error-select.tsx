"use client";
import { useState } from "react";

import { FilterSelect } from "@/shared/components";

import { teacherExamsPageText } from "../constants/teacher-exams-page-text";

type ErrorSelectProps = {
  value: string;
};

export const ErrorSelect = ({ value }: ErrorSelectProps) => {
  const [selected, setSelected] = useState<string>(value);

  return (
    <FilterSelect
      value={selected}
      options={teacherExamsPageText.table.errorOptions}
      onChange={setSelected}
      className="w-full"
    />
  );
};
