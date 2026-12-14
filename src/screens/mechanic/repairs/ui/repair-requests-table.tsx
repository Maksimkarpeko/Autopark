import { Button, Card, CardContent, StatusBadge, TableHeadCell } from "@/shared/components";

import type { RepairRequest } from "../types/mechanic-repairs-types";

import { mechanicRepairsPageText } from "../constants/mechanic-repairs-page-text";

const priorityTones = {
  Срочный: "danger",
  Обычный: "info",
} as const;

const statusTones = {
  Новая: "warning",
  "В работе": "info",
} as const;

type RepairRequestsTableProps = {
  requests: RepairRequest[];
};

export const RepairRequestsTable = ({ requests }: RepairRequestsTableProps) => {
  const text = mechanicRepairsPageText.requests;

  return (
    <Card>
      <CardContent className="px-0 pb-0">
        <div className="overflow-x-auto">
          <table className="w-full min-w-300 border-collapse text-left">
            <thead>
              <tr className="bg-slate-50">
                <TableHeadCell>{text.columns.date}</TableHeadCell>
                <TableHeadCell>{text.columns.vehicle}</TableHeadCell>
                <TableHeadCell>{text.columns.instructor}</TableHeadCell>
                <TableHeadCell>{text.columns.description}</TableHeadCell>
                <TableHeadCell>{text.columns.priority}</TableHeadCell>
                <TableHeadCell>{text.columns.status}</TableHeadCell>
                <TableHeadCell>{text.columns.action}</TableHeadCell>
              </tr>
            </thead>
            <tbody>
              {requests.map((request) => (
                <tr key={request.id} className="border-t align-top text-sm">
                  <td className="px-4 py-3 text-xs text-slate-600">{request.date}</td>
                  <td className="px-4 py-3">
                    <p className="font-semibold text-slate-900">{request.vehicle}</p>
                    <p className="font-mono text-xs text-slate-500">{request.plate}</p>
                  </td>
                  <td className="px-4 py-3 text-xs text-slate-600">{request.instructor}</td>
                  <td className="px-4 py-3 text-slate-700">{request.description}</td>
                  <td className="px-4 py-3">
                    <StatusBadge tone={priorityTones[request.priority]}>
                      {request.priority}
                    </StatusBadge>
                  </td>
                  <td className="px-4 py-3">
                    <StatusBadge tone={statusTones[request.status]}>{request.status}</StatusBadge>
                  </td>
                  <td className="px-4 py-3">
                    <Button
                      type="button"
                      size="xs"
                      className={
                        request.status === "Новая"
                          ? "bg-emerald-800 text-white hover:bg-emerald-900"
                          : "bg-white text-slate-800 ring-1 ring-slate-200"
                      }
                    >
                      {request.status === "Новая" ? text.accept : text.close}
                    </Button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </CardContent>
    </Card>
  );
};
