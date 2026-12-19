import { create } from "zustand";

import { getErrorMessage } from "@/shared/api";

import type { MaintenanceRequest, MaintenanceResponse } from "../";

import { addMaintenance, deleteMaintenance, listMaintenance } from "../api/maintenance-api";

type MaintenanceState = {
  items: MaintenanceResponse[];
  current: MaintenanceResponse | null;
  isLoading: boolean;
  error: string | null;
  fetchMaintenance: (vehicleId: number) => Promise<void>;
  addMaintenance: (vehicleId: number, data: MaintenanceRequest) => Promise<MaintenanceResponse>;
  deleteMaintenance: (id: number) => Promise<void>;
  clearError: () => void;
};

export const useMaintenanceStore = create<MaintenanceState>()((set) => ({
  items: [],
  current: null,
  isLoading: false,
  error: null,

  fetchMaintenance: async (vehicleId) => {
    set({ isLoading: true, error: null });
    try {
      const items = await listMaintenance(vehicleId);
      set({ items, isLoading: false });
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  addMaintenance: async (vehicleId, data) => {
    set({ isLoading: true, error: null });
    try {
      const item = await addMaintenance(vehicleId, data);
      set((state) => ({ items: [...state.items, item], current: item, isLoading: false }));
      return item;
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  deleteMaintenance: async (id) => {
    set({ isLoading: true, error: null });
    try {
      await deleteMaintenance(id);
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
