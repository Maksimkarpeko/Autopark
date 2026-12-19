import { apiDelete, apiGet, apiPost, apiPut } from "@/shared/api";

import type { SitePage, SiteRequest, SiteResponse } from "../";

export function listSites(
  params: {
    search?: string;
    page?: number;
    pageSize?: number;
  } = {},
): Promise<SitePage> {
  return apiGet<SitePage>("/sites", params);
}

export function getSite(id: number): Promise<SiteResponse> {
  return apiGet<SiteResponse>(`/sites/${id}`);
}

export function createSite(data: SiteRequest): Promise<SiteResponse> {
  return apiPost<SiteResponse>("/sites", data);
}

export function updateSite(id: number, data: SiteRequest): Promise<SiteResponse> {
  return apiPut<SiteResponse>(`/sites/${id}`, data);
}

export async function deleteSite(id: number): Promise<void> {
  await apiDelete(`/sites/${id}`);
}
