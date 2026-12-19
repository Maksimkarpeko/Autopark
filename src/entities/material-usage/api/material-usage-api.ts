import { apiGet, apiPost } from "@/shared/api";

import type {
  MaterialUsagePage,
  MaterialUsageQuery,
  MaterialUsageRequest,
  MaterialUsageResponse,
} from "../";

export function listMaterialUsage(
  params: Partial<MaterialUsageQuery> = {},
): Promise<MaterialUsagePage> {
  return apiGet<MaterialUsagePage>("/material-usage", params);
}

export function createMaterialUsage(data: MaterialUsageRequest): Promise<MaterialUsageResponse> {
  return apiPost<MaterialUsageResponse>("/material-usage", data);
}
