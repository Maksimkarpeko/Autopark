export type RequestPriority = "Срочный" | "Обычный";
export type RequestStatus = "Новая" | "В работе";

export type RepairRequest = {
  id: string;
  date: string;
  vehicle: string;
  plate: string;
  instructor: string;
  description: string;
  priority: RequestPriority;
  status: RequestStatus;
};

export type PlannedService = {
  id: string;
  vehicle: string;
  plate: string;
  remaining: string;
  date: string;
};
