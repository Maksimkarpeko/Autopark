import { create } from "zustand";

import { getErrorMessage } from "@/shared/api";

import type { MaterialUsageQuery, MaterialUsageRequest, MaterialUsageResponse } from "../";

import { createMaterialUsage, listMaterialUsage } from "../api/material-usage-api";

type MaterialUsageState = {
  items: MaterialUsageResponse[];
  total: number;
  isLoading: boolean;
  error: string | null;
  fetchUsage: (params?: Partial<MaterialUsageQuery>) => Promise<void>;
  createUsage: (data: MaterialUsageRequest) => Promise<MaterialUsageResponse>;
  clearError: () => void;
};

export const useMaterialUsageStore = create<MaterialUsageState>()((set) => ({
  items: [],
  total: 0,
  isLoading: false,
  error: null,

  fetchUsage: async (params) => {
    set({ isLoading: true, error: null });
    try {
      const page = await listMaterialUsage(params);
      set({ items: page.items, total: page.total, isLoading: false });
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  createUsage: async (data) => {
    set({ isLoading: true, error: null });
    try {
      const usage = await createMaterialUsage(data);
      set((state) => ({
        items: [usage, ...state.items],
        total: state.total + 1,
        isLoading: false,
      }));
      return usage;
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  clearError: () => set({ error: null }),
}));
