import { Printer, PenLine, SlidersHorizontal } from "lucide-react";

import {
  Badge,
  Button,
  Card,
  CardContent,
  CardFooter,
  CardHeader,
  CardTitle,
  FilterSelect,
  SearchField,
  TableHeadCell,
} from "@/shared/components";

import type { ExamStudent } from "../types/teacher-exams-types";

import { teacherExamsPageText } from "../constants/teacher-exams-page-text";

import { ErrorSelect } from "./error-select";
import { ExamGaiBadge } from "./exam-gai-badge";
import { ExamResultBadge } from "./exam-result-badge";

type AttestationTableProps = {
  students: ExamStudent[];
  search: string;
  onSearchChange: (value: string) => void;
  filter: string;
  onFilterChange: (value: string) => void;
};

const noteToneClasses: Record<ExamStudent["noteTone"], string> = {
  default: "text-slate-500",
  danger: "text-rose-600",
  info: "text-blue-600",
};

export const AttestationTable = ({
  filter,
  onFilterChange,
  onSearchChange,
  search,
  students,
}: AttestationTableProps) => {
  const text = teacherExamsPageText;
  const filterOptions = Object.values(text.filterOptions);

  return (
    <Card>
      <CardHeader className="flex flex-wrap items-center justify-between gap-3">
        <CardTitle className="flex flex-wrap items-center gap-2 text-sm font-semibold text-slate-900">
          {text.table.title}
          <Badge variant="secondary" className="font-medium text-slate-600">
            {students.length} {text.table.studentsCount}
          </Badge>
        </CardTitle>

        <div className="flex flex-wrap items-center gap-2">
          <SearchField
            value={search}
            onChange={onSearchChange}
            placeholder={text.searchPlaceholder}
            className="w-64"
          />

          <FilterSelect
            value={filter}
            options={filterOptions}
            onChange={onFilterChange}
            icon={SlidersHorizontal}
            align="end"
          />
        </div>
      </CardHeader>

      <CardContent className="px-0 pb-0">
        <div className="overflow-x-auto">
          <table className="w-full min-w-325 border-collapse text-left">
            <thead>
              <tr className="bg-slate-50">
                <TableHeadCell>{text.table.columns.index}</TableHeadCell>
                <TableHeadCell>{text.table.columns.student}</TableHeadCell>
                <TableHeadCell>{text.table.columns.ticket}</TableHeadCell>
                <TableHeadCell>{text.table.columns.errors}</TableHeadCell>
                <TableHeadCell>{text.table.columns.result}</TableHeadCell>
                <TableHeadCell>{text.table.columns.comment}</TableHeadCell>
                <TableHeadCell>{text.table.columns.gai}</TableHeadCell>
              </tr>
            </thead>
            <tbody>
              {students.map((student) => (
                <tr key={student.id} className="border-t align-top text-sm">
                  <td className="px-4 py-3 text-xs font-semibold text-slate-400">
                    {student.index}
                  </td>

                  <td className="px-4 py-3">
                    <div className="flex items-center gap-2">
                      <span className="flex size-8 shrink-0 items-center justify-center rounded-full bg-slate-100 text-[0.6rem] font-semibold text-slate-600">
                        {student.name
                          .split(" ")
                          .slice(0, 2)
                          .map((part) => part[0])
                          .join("")}
                      </span>
                      <div>
                        <p className="font-semibold text-slate-900">{student.name}</p>
                        <p className={`text-xs ${noteToneClasses[student.noteTone]}`}>
                          {student.note}
                        </p>
                      </div>
                    </div>
                  </td>

                  <td className="px-4 py-3">
                    <span className="flex flex-col items-center text-xs text-slate-500">
                      {text.table.ticketPrefix}
                      <b className="text-sm text-slate-900">{student.ticket}</b>
                    </span>
                  </td>

                  <td className="px-4 py-3">
                    <ErrorSelect value={student.errors} />
                  </td>

                  <td className="px-4 py-3">
                    <ExamResultBadge status={student.result} />
                  </td>

                  <td className="px-4 py-3 text-xs text-slate-500">{student.comment}</td>

                  <td className="px-4 py-3">
                    <ExamGaiBadge status={student.gaiStatus} />
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </CardContent>

      <CardFooter className="flex-wrap items-center justify-end gap-3 border-t bg-slate-50">
        <Button type="button" size="sm" variant="outline" className="gap-2">
          <Printer size={14} />
          {text.actions.print}
        </Button>
        <Button
          type="button"
          size="sm"
          className="gap-2 bg-emerald-800 text-white hover:bg-emerald-900"
        >
          <PenLine size={14} />
          {text.actions.sign}
        </Button>
      </CardFooter>
    </Card>
  );
};
