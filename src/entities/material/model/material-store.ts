import { create } from "zustand";

import { getErrorMessage } from "@/shared/api";

import type {
  MaterialListQuery,
  MaterialReportResponse,
  MaterialRequest,
  MaterialResponse,
} from "../";

import {
  createMaterial,
  getMaterial,
  getMaterialsReport,
  listMaterials,
  updateMaterial,
} from "../api/material-api";

type MaterialState = {
  items: MaterialResponse[];
  current: MaterialResponse | null;
  report: MaterialReportResponse | null;
  total: number;
  isLoading: boolean;
  error: string | null;
  fetchMaterials: (params?: Partial<MaterialListQuery>) => Promise<void>;
  fetchMaterial: (id: number) => Promise<MaterialResponse>;
  fetchReport: (from?: string, to?: string) => Promise<MaterialReportResponse>;
  createMaterial: (data: MaterialRequest) => Promise<MaterialResponse>;
  updateMaterial: (id: number, data: MaterialRequest) => Promise<MaterialResponse>;
  clearError: () => void;
};

export const useMaterialStore = create<MaterialState>()((set) => ({
  items: [],
  current: null,
  report: null,
  total: 0,
  isLoading: false,
  error: null,

  fetchMaterials: async (params) => {
    set({ isLoading: true, error: null });
    try {
      const page = await listMaterials(params);
      set({ items: page.items, total: page.total, isLoading: false });
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  fetchMaterial: async (id) => {
    set({ isLoading: true, error: null });
    try {
      const material = await getMaterial(id);
      set({ current: material, isLoading: false });
      return material;
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  fetchReport: async (from, to) => {
    set({ isLoading: true, error: null });
    try {
      const report = await getMaterialsReport(from, to);
      set({ report, isLoading: false });
      return report;
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  createMaterial: async (data) => {
    set({ isLoading: true, error: null });
    try {
      const material = await createMaterial(data);
      set((state) => ({ items: [...state.items, material], current: material, isLoading: false }));
      return material;
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  updateMaterial: async (id, data) => {
    set({ isLoading: true, error: null });
    try {
      const material = await updateMaterial(id, data);
      set((state) => ({
        items: state.items.map((item) => (item.id === id ? material : item)),
        current: material,
        isLoading: false,
      }));
      return material;
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  clearError: () => set({ error: null }),
}));
