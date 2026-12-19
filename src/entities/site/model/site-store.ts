import { create } from "zustand";

import { getErrorMessage } from "@/shared/api";

import type { SiteRequest, SiteResponse } from "../";

import { createSite, deleteSite, getSite, listSites, updateSite } from "../api/site-api";

type SiteState = {
  items: SiteResponse[];
  current: SiteResponse | null;
  total: number;
  isLoading: boolean;
  error: string | null;
  fetchSites: (params?: { search?: string; page?: number; pageSize?: number }) => Promise<void>;
  fetchSite: (id: number) => Promise<SiteResponse>;
  createSite: (data: SiteRequest) => Promise<SiteResponse>;
  updateSite: (id: number, data: SiteRequest) => Promise<SiteResponse>;
  deleteSite: (id: number) => Promise<void>;
  clearError: () => void;
};

export const useSiteStore = create<SiteState>()((set) => ({
  items: [],
  current: null,
  total: 0,
  isLoading: false,
  error: null,

  fetchSites: async (params) => {
    set({ isLoading: true, error: null });
    try {
      const page = await listSites(params);
      set({ items: page.items, total: page.total, isLoading: false });
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  fetchSite: async (id) => {
    set({ isLoading: true, error: null });
    try {
      const site = await getSite(id);
      set({ current: site, isLoading: false });
      return site;
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  createSite: async (data) => {
    set({ isLoading: true, error: null });
    try {
      const site = await createSite(data);
      set((state) => ({ items: [...state.items, site], current: site, isLoading: false }));
      return site;
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  updateSite: async (id, data) => {
    set({ isLoading: true, error: null });
    try {
      const site = await updateSite(id, data);
      set((state) => ({
        items: state.items.map((item) => (item.id === id ? site : item)),
        current: site,
        isLoading: false,
      }));
      return site;
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  deleteSite: async (id) => {
    set({ isLoading: true, error: null });
    try {
      await deleteSite(id);
      set((state) => ({
        items: state.items.filter((item) => item.id !== id),
        current: state.current?.id === id ? null : state.current,
        isLoading: false,
      }));
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  clearError: () => set({ error: null }),
}));
