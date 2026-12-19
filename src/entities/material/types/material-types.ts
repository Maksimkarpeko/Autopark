import type { Page } from "@/entities/common";

export type MaterialListQuery = {
  search: string;
  page: number;
  pageSize: number;
};

export type MaterialRequest = {
  name: string;
  unit: string;
  stock: number;
  minStock: number;
  note: string;
};

export type MaterialResponse = {
  id: number;
  name: string;
  unit: string;
  stock: number;
  minStock: number;
  note: string | null;
  lowStock: boolean;
  usedTotal: number;
};

export type MaterialPage = Page<MaterialResponse>;

export type MaterialReportItem = {
  materialId: number;
  name: string;
  unit: string;
  openingBalance: number;
  used: number;
  endingBalance: number;
  minStock: number;
};

export type MaterialReportResponse = {
  from: string;
  to: string;
  items: MaterialReportItem[];
  totalUsed: number;
};
