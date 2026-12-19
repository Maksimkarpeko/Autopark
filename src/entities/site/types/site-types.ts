import type { Page } from "@/entities/common";

export type SiteRequest = {
  name: string;
  address: string;
};

export type SiteResponse = {
  id: number;
  name: string;
  address: string | null;
};

export type SitePage = Page<SiteResponse>;
