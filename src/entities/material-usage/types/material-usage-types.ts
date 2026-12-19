import type { Page } from "@/entities/common";

export type MaterialUsageQuery = {
  from: string;
  to: string;
  materialId: number;
  vehicleId: number;
  page: number;
  pageSize: number;
};

export type MaterialUsageRequest = {
  materialId: number;
  vehicleId: number | null;
  amount: number;
  note: string;
  usedAt: string;
};

export type MaterialUsageResponse = {
  id: number;
  materialId: number;
  materialName: string;
  vehicleId: number | null;
  vehiclePlate: string | null;
  employeeId: number | null;
  employeeName: string | null;
  amount: number;
  note: string | null;
  usedAt: string;
  createdAt: string;
};

export type MaterialUsagePage = Page<MaterialUsageResponse>;
