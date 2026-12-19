import { create } from "zustand";

import { getErrorMessage } from "@/shared/api";

import type {
  VehicleListQuery,
  VehicleRequest,
  VehicleResponse,
  VehicleStatusRequest,
  VehicleUtilizationResponse,
} from "../";

import {
  createVehicle,
  getUtilization,
  getVehicle,
  listVehicles,
  retireVehicle,
  setVehicleStatus,
  updateVehicle,
} from "../api/vehicle-api";

type VehicleState = {
  items: VehicleResponse[];
  current: VehicleResponse | null;
  utilization: VehicleUtilizationResponse | null;
  total: number;
  isLoading: boolean;
  error: string | null;
  fetchVehicles: (params?: Partial<VehicleListQuery>) => Promise<void>;
  fetchVehicle: (id: number) => Promise<VehicleResponse>;
  fetchUtilization: (from?: string, to?: string) => Promise<VehicleUtilizationResponse>;
  createVehicle: (data: VehicleRequest) => Promise<VehicleResponse>;
  updateVehicle: (id: number, data: VehicleRequest) => Promise<VehicleResponse>;
  setStatus: (id: number, data: VehicleStatusRequest) => Promise<VehicleResponse>;
  retireVehicle: (id: number) => Promise<void>;
  clearError: () => void;
};

export const useVehicleStore = create<VehicleState>()((set) => ({
  items: [],
  current: null,
  utilization: null,
  total: 0,
  isLoading: false,
  error: null,

  fetchVehicles: async (params) => {
    set({ isLoading: true, error: null });
    try {
      const page = await listVehicles(params);
      set({ items: page.items, total: page.total, isLoading: false });
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  fetchVehicle: async (id) => {
    set({ isLoading: true, error: null });
    try {
      const vehicle = await getVehicle(id);
      set({ current: vehicle, isLoading: false });
      return vehicle;
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  fetchUtilization: async (from, to) => {
    set({ isLoading: true, error: null });
    try {
      const utilization = await getUtilization(from, to);
      set({ utilization, isLoading: false });
      return utilization;
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  createVehicle: async (data) => {
    set({ isLoading: true, error: null });
    try {
      const vehicle = await createVehicle(data);
      set((state) => ({ items: [...state.items, vehicle], current: vehicle, isLoading: false }));
      return vehicle;
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  updateVehicle: async (id, data) => {
    set({ isLoading: true, error: null });
    try {
      const vehicle = await updateVehicle(id, data);
      set((state) => ({
        items: state.items.map((item) => (item.id === id ? vehicle : item)),
        current: vehicle,
        isLoading: false,
      }));
      return vehicle;
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  setStatus: async (id, data) => {
    set({ isLoading: true, error: null });
    try {
      const vehicle = await setVehicleStatus(id, data);
      set((state) => ({
        items: state.items.map((item) => (item.id === id ? vehicle : item)),
        current: vehicle,
        isLoading: false,
      }));
      return vehicle;
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  retireVehicle: async (id) => {
    set({ isLoading: true, error: null });
    try {
      await retireVehicle(id);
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
