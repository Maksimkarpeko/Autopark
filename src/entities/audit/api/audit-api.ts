import { apiGet } from "@/shared/api";

import type { AuditListQuery, AuditPage, AuditResponse } from "../";

export function listAuditLog(params: Partial<AuditListQuery> = {}): Promise<AuditPage> {
  return apiGet<AuditPage>("/audit-log", params);
}

export function getAuditEntry(id: number): Promise<AuditResponse> {
  return apiGet<AuditResponse>(`/audit-log/${id}`);
}
