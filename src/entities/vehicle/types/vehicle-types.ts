import type { Page, RefResponse, VehicleRef } from "@/entities/common";

export type VehicleStatus = "active" | "maintenance" | "retired";
export type Transmission = "manual" | "auto";

export type VehicleRequest = {
  brand: string;
  model: string;
  plate: string;
  year: number | null;
  transmission: Transmission;
  category: string;
  note: string;
  instructorId: number | null;
};

export type VehicleStatusRequest = {
  status: VehicleStatus;
};

export type VehicleListQuery = {
  search: string;
  status: VehicleStatus | "";
  transmission: Transmission | "";
  instructorId: number;
  page: number;
  pageSize: number;
};

export type VehicleResponse = {
  id: number;
  brand: string;
  model: string;
  title: string;
  plate: string;
  year: number | null;
  transmission: Transmission;
  category: string;
  note: string | null;
  status: VehicleStatus;
  instructor: RefResponse | null;
  lastService: string | null;
  nextServiceDue: string | null;
  serviceOverdue: boolean;
};

export type VehiclePage = Page<VehicleResponse>;

export type VehicleUtilizationItem = {
  vehicleId: number;
  plate: string;
  model: string;
  status: VehicleStatus;
  instructorName: string | null;
  lessonsCount: number;
  plannedHours: number;
  doneHours: number;
  usagePercent: number;
  available: boolean;
};

export type VehicleUtilizationResponse = {
  from: string;
  to: string;
  items: VehicleUtilizationItem[];
};

export type { VehicleRef };
