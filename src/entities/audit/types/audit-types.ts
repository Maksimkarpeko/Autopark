import type { UserRole } from "@/entities/common";

export type AuditListQuery = {
  actorId: number;
  action: string;
  entity: string;
  from: string;
  to: string;
  page: number;
  pageSize: number;
};

export type AuditResponse = {
  id: number;
  userId: number | null;
  role: UserRole | null;
  action: string;
  entity: string | null;
  entityId: number | null;
  path: string | null;
  status: number;
  ip: string | null;
  details: string | null;
  createdAt: string;
};

export type AuditPage = {
  items: AuditResponse[];
  total: number;
  page: number;
  pageSize: number;
};
