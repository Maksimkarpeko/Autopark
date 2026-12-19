import { apiGet } from "@/shared/api";

import type { HealthResponse } from "../";

export function getHealth(): Promise<HealthResponse> {
  return apiGet<HealthResponse>("/health", undefined, false);
}
