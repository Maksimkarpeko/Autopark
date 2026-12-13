import { CheckCircle2, Clock3, ExternalLink, XCircle } from "lucide-react";

import {
  Badge,
  Button,
  Card,
  CardContent,
  CardFooter,
  CardHeader,
  CardTitle,
} from "@/shared/components";

import type { StudentResult } from "../types/teacher-results-types";

import { teacherResultsPageText } from "../constants/teacher-results-page-text";

import { GaiStatusBadge } from "./gai-status-badge";
import { ResultStatusBadge } from "./result-status-badge";

type ResultsTableProps = {
  results: StudentResult[];
};

export const ResultsTable = ({ results }: ResultsTableProps) => {
  const text = teacherResultsPageText.results;

  return (
    <Card>
      <CardHeader className="grid-cols-[1fr_auto] items-center">
        <CardTitle className="flex items-center gap-2 text-sm font-semibold text-slate-900">
          {text.title}
          <Badge variant="secondary" className="font-medium text-slate-600">
            {results.length} {text.countLabel}
          </Badge>
        </CardTitle>

        <span className="flex items-center gap-1.5 text-xs text-slate-500">
          <span className="size-1.5 rounded-full bg-emerald-600" />
          {text.synced}
        </span>
      </CardHeader>

      <CardContent className="px-0 pb-0">
        <div className="overflow-x-auto">
          <table className="w-full min-w-300 border-collapse text-left">
            <thead>
              <tr className="bg-slate-50">
                <th className="px-4 py-2.5 text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
                  {text.columns.date}
                </th>
                <th className="px-4 py-2.5 text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
                  {text.columns.student}
                </th>
                <th className="px-4 py-2.5 text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
                  {text.columns.group}
                </th>
                <th className="px-4 py-2.5 text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
                  {text.columns.check}
                </th>
                <th className="px-4 py-2.5 text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
                  {text.columns.result}
                </th>
                <th className="px-4 py-2.5 text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
                  {text.columns.status}
                </th>
                <th className="px-4 py-2.5 text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
                  {text.columns.gai}
                </th>
                <th className="px-4 py-2.5 text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
                  {text.columns.actions}
                </th>
              </tr>
            </thead>
            <tbody>
              {results.map((result) => (
                <tr key={result.id} className="border-t align-top text-sm">
                  <td className="whitespace-pre-line px-4 py-3 text-xs text-slate-600">
                    {result.date}
                  </td>

                  <td className="px-4 py-3">
                    <p className="flex items-center gap-1 font-semibold text-slate-900">
                      {result.student}
                      <ExternalLink size={12} className="text-slate-400" />
                    </p>
                    <p className="mt-1 text-xs text-slate-500">{result.contract}</p>
                  </td>

                  <td className="px-4 py-3">
                    <Badge variant="secondary" className="bg-slate-100 text-slate-700">
                      {result.group}
                    </Badge>
                  </td>

                  <td className="px-4 py-3">
                    <p className="font-medium text-slate-900">{result.checkType}</p>
                    <p className="mt-1 text-xs text-slate-500">{result.topic}</p>
                  </td>

                  <td className="px-4 py-3">
                    <span
                      className={`font-semibold ${
                        result.status === "failed" ? "text-rose-700" : "text-slate-900"
                      }`}
                    >
                      {result.score}
                    </span>
                    {result.mistakes ? (
                      <span className="ml-1 text-xs text-slate-500">({result.mistakes})</span>
                    ) : null}
                  </td>

                  <td className="px-4 py-3">
                    <ResultStatusBadge status={result.status} />
                  </td>

                  <td className="px-4 py-3">
                    <GaiStatusBadge status={result.gaiStatus} />
                  </td>

                  <td className="px-4 py-3">
                    <Button
                      type="button"
                      size="xs"
                      variant="outline"
                      className="gap-1.5 whitespace-nowrap"
                    >
                      {result.status === "expected" ? (
                        <>
                          <CheckCircle2 size={12} />
                          {text.actions.add}
                        </>
                      ) : (
                        <>
                          {result.status === "failed" ? (
                            <XCircle size={12} />
                          ) : (
                            <Clock3 size={12} />
                          )}
                          {text.actions.edit}
                        </>
                      )}
                    </Button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </CardContent>

      <CardFooter className="flex-wrap items-center justify-between gap-3 text-xs text-slate-500">
        <span>
          {text.pagination.shown} {results.length} {text.pagination.of} 71 {text.pagination.records}
        </span>

        <div className="flex items-center gap-2">
          <Button type="button" size="xs" variant="ghost" disabled>
            {text.pagination.previous}
          </Button>
          <span className="flex size-6 items-center justify-center rounded bg-slate-100 font-semibold text-slate-900">
            1
          </span>
          <Button type="button" size="xs" variant="ghost">
            {text.pagination.next}
          </Button>
        </div>
      </CardFooter>
    </Card>
  );
};
