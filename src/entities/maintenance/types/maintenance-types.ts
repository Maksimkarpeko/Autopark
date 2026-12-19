export type MaintenanceRequest = {
  kind: string;
  performedAt: string;
  nextDueAt: string;
  mileage: number | null;
  note: string;
};

export type MaintenanceResponse = {
  id: number;
  vehicleId: number;
  kind: string;
  performedAt: string;
  nextDueAt: string | null;
  mileage: number | null;
  note: string | null;
  performedBy: { id: number; name: string } | null;
};
